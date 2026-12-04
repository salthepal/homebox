package recurring

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sysadminsmedia/homebox/backend/internal/custom/projects"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/upstream"
)

// Maintenance is the upstream maintenance side (upstream.Maintenance implements it).
type Maintenance interface {
	CreateScheduled(ctx context.Context, gid, entityID uuid.UUID, in upstream.ScheduledInput) (uuid.UUID, error)
	State(ctx context.Context, gid, id uuid.UUID) (upstream.EntryState, error)
	Delete(ctx context.Context, gid, id uuid.UUID) error
}

// Entities resolves item names in a group (upstream.Entities implements it).
type Entities interface {
	Names(ctx context.Context, gid uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// GroupsExist reports which of ids are existing groups (upstream.Groups.ExistingIDs).
type GroupsExist func(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]struct{}, error)

// Service manages schedules and keeps their open maintenance entries in step. All writes of
// one group run under a per-group lock, so the ent hook, the hourly task and API calls never
// interleave; the conditional updates in Store are a second line of defence.
type Service struct {
	store    *Store
	maint    Maintenance
	entities Entities
	groups   GroupsExist
	locks    sync.Map // group ID -> *sync.Mutex

	queue chan uuid.UUID
}

// NewService builds the service. groups may be nil (deleted groups are then not swept).
func NewService(store *Store, maint Maintenance, entities Entities, groups GroupsExist) *Service {
	return &Service{store: store, maint: maint, entities: entities, groups: groups, queue: make(chan uuid.UUID, 256)}
}

func (s *Service) lock(gid uuid.UUID) func() {
	m, _ := s.locks.LoadOrStore(gid, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// ---- validation ----

func normalize(in *Input) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	switch {
	case in.Name == "":
		return fmt.Errorf("%w: name required", ErrInvalid)
	case len(in.Name) > maxName:
		return fmt.Errorf("%w: name must be at most %d bytes", ErrInvalid, maxName)
	case len(in.Description) > maxDescription:
		return fmt.Errorf("%w: description must be at most %d bytes", ErrInvalid, maxDescription)
	case in.EntityID == uuid.Nil:
		return fmt.Errorf("%w: entity_id required", ErrInvalid)
	case in.IntervalN < 1 || in.IntervalN > maxInterval:
		return fmt.Errorf("%w: interval_n must be 1..%d", ErrInvalid, maxInterval)
	case in.NextDate.IsZero():
		return fmt.Errorf("%w: next_date required", ErrInvalid)
	}
	switch in.IntervalUnit {
	case UnitDay, UnitWeek, UnitMonth, UnitYear:
	default:
		return fmt.Errorf("%w: interval_unit must be day, week, month or year", ErrInvalid)
	}
	switch in.Anchor {
	case "":
		in.Anchor = AnchorCompletion
	case AnchorCompletion, AnchorFixed:
	default:
		return fmt.Errorf("%w: anchor must be completion or fixed", ErrInvalid)
	}
	if err := projects.ValidateMoney("est_cost", in.EstCost); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalid, strings.TrimPrefix(err.Error(), projects.ErrInvalid.Error()+": "))
	}
	in.NextDate = day(in.NextDate)
	return nil
}

func (s *Service) requireEntity(ctx context.Context, gid, id uuid.UUID) error {
	names, err := s.entities.Names(ctx, gid, []uuid.UUID{id})
	if err != nil {
		return err
	}
	if _, ok := names[id]; !ok {
		return fmt.Errorf("%w: item %s not found", ErrInvalid, id)
	}
	return nil
}

// ---- reads ----

// List returns the group's schedules (one item's when entityID is set), soonest first.
func (s *Service) List(ctx context.Context, gid uuid.UUID, entityID *uuid.UUID) ([]View, error) {
	ss, err := s.store.list(ctx, gid, entityID, false)
	if err != nil {
		return nil, err
	}
	return s.views(ctx, gid, ss)
}

// Get returns one schedule.
func (s *Service) Get(ctx context.Context, gid, id uuid.UUID) (View, error) {
	sc, err := s.store.get(ctx, gid, id)
	if err != nil {
		return View{}, err
	}
	vs, err := s.views(ctx, gid, []Schedule{sc})
	if err != nil {
		return View{}, err
	}
	return vs[0], nil
}

func (s *Service) views(ctx context.Context, gid uuid.UUID, ss []Schedule) ([]View, error) {
	ids := make([]uuid.UUID, len(ss))
	for i, sc := range ss {
		ids[i] = sc.EntityID
	}
	names, err := s.entities.Names(ctx, gid, ids)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(ss))
	for i, sc := range ss {
		out[i] = View{Schedule: sc, EntityName: names[sc.EntityID]}
	}
	return out, nil
}

// ---- writes ----

// Create adds a schedule and creates its first open entry right away.
func (s *Service) Create(ctx context.Context, gid uuid.UUID, in Input) (View, error) {
	if err := normalize(&in); err != nil {
		return View{}, err
	}
	if err := s.requireEntity(ctx, gid, in.EntityID); err != nil {
		return View{}, err
	}
	defer s.lock(gid)()
	sc, err := s.store.create(ctx, gid, in)
	if err != nil {
		return View{}, err
	}
	if err := s.ensureLocked(ctx, gid); err != nil {
		return View{}, err
	}
	return s.Get(ctx, gid, sc.ID)
}

// Update replaces a schedule's fields. A pending completion is processed first; the open entry
// is then replaced by one with the new values (or removed, when the schedule is paused).
func (s *Service) Update(ctx context.Context, gid, id uuid.UUID, in Input) (View, error) {
	if err := normalize(&in); err != nil {
		return View{}, err
	}
	if err := s.requireEntity(ctx, gid, in.EntityID); err != nil {
		return View{}, err
	}
	unlock := s.lock(gid)
	err := func() error {
		cur, err := s.settle(ctx, gid, id)
		if err != nil {
			return err
		}
		if err := s.dropOpen(ctx, cur); err != nil {
			return err
		}
		if err := s.store.replace(ctx, cur, in); err != nil {
			return err
		}
		return s.ensureLocked(ctx, gid)
	}()
	unlock()
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, gid, id)
}

// Delete removes a schedule. Its open entry is removed too unless keepEntry is set; entries
// already completed are history and always stay.
func (s *Service) Delete(ctx context.Context, gid, id uuid.UUID, keepEntry bool) error {
	defer s.lock(gid)()
	cur, err := s.settle(ctx, gid, id)
	if err != nil {
		return err
	}
	if !keepEntry {
		if err := s.dropOpen(ctx, cur); err != nil {
			return err
		}
	}
	return s.store.delete(ctx, gid, id)
}

// Skip drops the open entry and moves the schedule to the following due date.
func (s *Service) Skip(ctx context.Context, gid, id uuid.UUID) (View, error) {
	unlock := s.lock(gid)
	err := func() error {
		cur, err := s.settle(ctx, gid, id)
		if err != nil {
			return err
		}
		if err := s.dropOpen(ctx, cur); err != nil {
			return err
		}
		if _, err := s.store.advance(ctx, cur, nil, NextAfterSkip(cur), nil); err != nil {
			return err
		}
		return s.ensureLocked(ctx, gid)
	}()
	unlock()
	if err != nil {
		return View{}, err
	}
	return s.Get(ctx, gid, id)
}

// settle processes a completed open entry of one schedule (so an edit or skip never loses a
// completion) and returns the schedule as it then is.
func (s *Service) settle(ctx context.Context, gid, id uuid.UUID) (Schedule, error) {
	cur, err := s.store.get(ctx, gid, id)
	if err != nil {
		return Schedule{}, err
	}
	if cur.CurrentEntryID == nil {
		return cur, nil
	}
	st, err := s.maint.State(ctx, gid, *cur.CurrentEntryID)
	if err != nil {
		return Schedule{}, err
	}
	if st.Exists && st.CompletedDate != nil {
		if _, err := s.store.advance(ctx, cur, cur.CurrentEntryID, NextAfterCompletion(cur, *st.CompletedDate), st.CompletedDate); err != nil {
			return Schedule{}, err
		}
		return s.store.get(ctx, gid, id)
	}
	return cur, nil
}

// dropOpen deletes the schedule's open (not completed) entry, if any, and forgets it.
func (s *Service) dropOpen(ctx context.Context, sc Schedule) error {
	if sc.CurrentEntryID == nil {
		return nil
	}
	st, err := s.maint.State(ctx, sc.GroupID, *sc.CurrentEntryID)
	if err != nil {
		return err
	}
	if st.Exists && st.CompletedDate == nil {
		if err := s.maint.Delete(ctx, sc.GroupID, *sc.CurrentEntryID); err != nil {
			return err
		}
	}
	return s.store.release(ctx, sc)
}

// ---- the engine ----

// Ensure brings every active schedule of a group in step with its maintenance entries:
//   - open entry still open: nothing to do;
//   - open entry completed: record the completion, move next_date on, create the next entry;
//   - open entry deleted by someone: treat it as skipped (move on one interval);
//   - item deleted: remove the schedule;
//   - no open entry: create one on next_date.
func (s *Service) Ensure(ctx context.Context, gid uuid.UUID) error {
	defer s.lock(gid)()
	return s.ensureLocked(ctx, gid)
}

func (s *Service) ensureLocked(ctx context.Context, gid uuid.UUID) error {
	ss, err := s.store.list(ctx, gid, nil, true)
	if err != nil {
		return err
	}
	var errs []error
	for _, sc := range ss {
		if err := s.ensureOne(ctx, sc); err != nil {
			errs = append(errs, fmt.Errorf("schedule %s: %w", sc.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Service) ensureOne(ctx context.Context, sc Schedule) error {
	if sc.CurrentEntryID != nil {
		st, err := s.maint.State(ctx, sc.GroupID, *sc.CurrentEntryID)
		if err != nil {
			return err
		}
		switch {
		case st.Exists && st.CompletedDate == nil:
			return nil
		case st.Exists:
			ok, err := s.store.advance(ctx, sc, sc.CurrentEntryID, NextAfterCompletion(sc, *st.CompletedDate), st.CompletedDate)
			if err != nil || !ok {
				return err
			}
		default:
			gone, err := s.entityGone(ctx, sc)
			if err != nil || gone {
				return err
			}
			ok, err := s.store.advance(ctx, sc, sc.CurrentEntryID, NextAfterSkip(sc), nil)
			if err != nil || !ok {
				return err
			}
		}
		if sc, err = s.store.get(ctx, sc.GroupID, sc.ID); err != nil {
			return err
		}
	}

	cost := 0.0
	if sc.EstCost != nil {
		cost = *sc.EstCost
	}
	id, err := s.maint.CreateScheduled(ctx, sc.GroupID, sc.EntityID, upstream.ScheduledInput{
		Name: sc.Name, Description: entryDescription(sc), Cost: cost, Date: sc.NextDate,
	})
	if errors.Is(err, upstream.ErrEntityNotFound) {
		_, err = s.entityGone(ctx, sc)
		return err
	}
	if err != nil {
		return err
	}
	ok, err := s.store.claim(ctx, sc, id)
	if err != nil || !ok {
		// Lost a race (or the claim failed): don't leave a second open entry behind.
		if derr := s.maint.Delete(ctx, sc.GroupID, id); derr != nil {
			log.Warn().Err(derr).Str("group_id", sc.GroupID.String()).Str("schedule_id", sc.ID.String()).
				Msg("recurring: failed to remove duplicate entry")
		}
	}
	return err
}

// entityGone removes the schedule when its item no longer exists in the group.
func (s *Service) entityGone(ctx context.Context, sc Schedule) (bool, error) {
	names, err := s.entities.Names(ctx, sc.GroupID, []uuid.UUID{sc.EntityID})
	if err != nil {
		return false, err
	}
	if _, ok := names[sc.EntityID]; ok {
		return false, nil
	}
	log.Info().Str("group_id", sc.GroupID.String()).Str("schedule_id", sc.ID.String()).
		Msg("recurring: item deleted, removing its schedule")
	if err := s.store.delete(ctx, sc.GroupID, sc.ID); err != nil && !errors.Is(err, ErrNotFound) {
		return true, err
	}
	return true, nil
}

// entryDescription is the open entry's description: the schedule's own text and a line that
// says where the entry comes from.
func entryDescription(sc Schedule) string {
	line := "Recurring: " + Summary(sc.IntervalN, sc.IntervalUnit)
	if sc.Anchor == AnchorFixed {
		line += " (fixed dates)"
	}
	if sc.Description == "" {
		return line
	}
	return sc.Description + "\n\n" + line
}

// Summary is "every month", "every 3 months", ...
func Summary(n int, unit string) string {
	if n == 1 {
		return "every " + unit
	}
	return "every " + strconv.Itoa(n) + " " + unit + "s"
}

// ---- background ----

// Enqueue asks for an Ensure of the group soon. It never blocks (it is called from an ent
// hook); when the queue is full the hourly pass catches up.
func (s *Service) Enqueue(gid uuid.UUID) {
	select {
	case s.queue <- gid:
	default:
	}
}

// Run processes enqueued groups after a short quiet period until ctx ends.
func (s *Service) Run(ctx context.Context, debounce time.Duration) error {
	pending := map[uuid.UUID]struct{}{}
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case gid := <-s.queue:
			pending[gid] = struct{}{}
			timer.Reset(debounce)
		case <-timer.C:
			for gid := range pending {
				if err := s.Ensure(ctx, gid); err != nil {
					log.Warn().Err(err).Str("group_id", gid.String()).Msg("recurring: ensure failed")
				}
			}
			clear(pending)
		}
	}
}

// EnsureAll is the periodic pass: it removes schedules of deleted groups, then ensures every
// group that has schedules (covering item deletions, which bypass hooks).
func (s *Service) EnsureAll(ctx context.Context) error {
	gids, err := s.store.groupIDs(ctx)
	if err != nil {
		return err
	}
	if s.groups != nil && len(gids) > 0 {
		exist, err := s.groups(ctx, gids)
		if err != nil {
			return err
		}
		kept := gids[:0]
		for _, gid := range gids {
			if _, ok := exist[gid]; ok {
				kept = append(kept, gid)
				continue
			}
			if n, err := s.store.deleteGroup(ctx, gid); err != nil {
				log.Warn().Err(err).Str("group_id", gid.String()).Msg("recurring: sweeping deleted group failed")
			} else {
				log.Info().Int("schedules", n).Str("group_id", gid.String()).Msg("recurring: removed schedules of a deleted group")
			}
		}
		gids = kept
	}
	var errs []error
	for _, gid := range gids {
		if err := s.Ensure(ctx, gid); err != nil {
			errs = append(errs, err)
		}
	}
	// Deactivated schedules of deleted items are swept too.
	for _, gid := range gids {
		if err := s.sweepInactive(ctx, gid); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *Service) sweepInactive(ctx context.Context, gid uuid.UUID) error {
	defer s.lock(gid)()
	ss, err := s.store.list(ctx, gid, nil, false)
	if err != nil {
		return err
	}
	for _, sc := range ss {
		if sc.Active {
			continue
		}
		if _, err := s.entityGone(ctx, sc); err != nil {
			return err
		}
	}
	return nil
}
