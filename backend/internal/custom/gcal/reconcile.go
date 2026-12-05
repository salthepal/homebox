package gcal

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/sysadminsmedia/homebox/backend/internal/custom/upstream"
)

// Enabled reports whether the Google settings are all configured.
func (s *Service) Enabled() bool { return s.cfg.GcalEnabled() }

// MaintenanceLister is the read side of upstream maintenance entries
// (upstream.MaintenanceReader implements it).
type MaintenanceLister interface {
	ListForGroup(ctx context.Context, gid uuid.UUID) ([]upstream.MaintenanceItem, error)
}

// MaintenanceProvider turns a group's maintenance entries into desired calendar events.
type MaintenanceProvider struct {
	Source  MaintenanceLister
	BaseURL string // HBOX_X_PUBLIC_BASE_URL, for deep links
}

// SourceType implements SourceProvider.
func (MaintenanceProvider) SourceType() string { return SourceMaintenance }

// Desired implements SourceProvider.
func (p MaintenanceProvider) Desired(ctx context.Context, gid uuid.UUID, conn Connection) ([]Desired, error) {
	items, err := p.Source.ListForGroup(ctx, gid)
	if err != nil {
		return nil, err
	}
	out := make([]Desired, 0, len(items))
	for _, it := range items {
		if d, ok := MaintenanceDesired(it, conn, p.BaseURL); ok {
			out = append(out, d)
		}
	}
	return out, nil
}

// Result counts what one reconcile did.
type Result struct {
	Inserted  int `json:"inserted"`
	Patched   int `json:"patched"`
	Deleted   int `json:"deleted"`
	Relinked  int `json:"relinked"`
	Unchanged int `json:"unchanged"`
}

// ReconcilerOptions tunes the reconciler. The zero value is production behavior.
type ReconcilerOptions struct {
	// Debounce is how long a group's changes are collected before it is reconciled
	// (default 10s).
	Debounce time.Duration
	// Now overrides the clock used for sync timestamps.
	Now func() time.Time
	// RunTimeout bounds one reconcile run, so a stalled Google call can't hold the group
	// lock indefinitely (default DefaultRunTimeout).
	RunTimeout time.Duration
}

// DefaultRunTimeout is the default deadline of one reconcile run.
const DefaultRunTimeout = 5 * time.Minute

// Reconciler keeps each group's Google calendar in line with Homebox (PLAN §7). It is safe
// for concurrent use; reconciles of one group never overlap.
type Reconciler struct {
	svc       *Service
	providers []SourceProvider
	opt       ReconcilerOptions

	queue chan uuid.UUID
}

// NewReconciler builds a reconciler over the given source providers.
func NewReconciler(svc *Service, opt ReconcilerOptions, providers ...SourceProvider) *Reconciler {
	if opt.Debounce <= 0 {
		opt.Debounce = 10 * time.Second
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.RunTimeout <= 0 {
		opt.RunTimeout = DefaultRunTimeout
	}
	return &Reconciler{svc: svc, providers: providers, opt: opt, queue: make(chan uuid.UUID, 256)}
}

type linkKey struct {
	typ string
	id  uuid.UUID
}

// Reconcile brings the group's calendar in line with its sources.
//
// Safety on the shared calendar (hard requirement): events are only patched or deleted when
// their ID is in x_gcal_links AND the event, as listed from the calendar, carries the
// Homebox owner marker. Foreign events are never touched, and the calendar is never cleared.
//
// It returns ErrNotConnected (no connection), *NotConfiguredError (Google not set up),
// ErrBroken (token dead, connection flagged), or ErrCalendarNotSet. The outcome is recorded
// on the connection (last sync / last error) for the settings page.
func (r *Reconciler) Reconcile(ctx context.Context, gid uuid.UUID) (res Result, err error) {
	mu := groupLock(gid) // shared with calendar switch, disconnect and reconnect (lock.go)
	mu.Lock()
	defer mu.Unlock()

	// The deadline starts once the lock is held: it bounds this run, not the wait for another.
	ctx, cancel := context.WithTimeout(ctx, r.opt.RunTimeout)
	defer cancel()

	client, conn, err := r.svc.Client(ctx, gid)
	if err != nil {
		return res, err
	}
	if conn.CalendarID == "" {
		return res, ErrCalendarNotSet
	}
	defer func() {
		msg := ""
		if err != nil {
			msg = err.Error()
			if errors.Is(err, ErrBroken) {
				msg = "Google rejected the saved credentials; reconnect Google Calendar"
			}
		}
		// Not recorded for a connection removed mid-run; nothing to update then.
		if rerr := r.svc.store.RecordSync(context.WithoutCancel(ctx), gid, r.opt.Now(), msg); rerr != nil && !errors.Is(rerr, ErrNotConnected) {
			log.Err(rerr).Str("group", gid.String()).Msg("recording google calendar sync result failed")
		}
	}()

	err = r.run(ctx, gid, client, conn, &res)
	return res, err
}

// runState is everything one reconcile run works from: the desired set, the stored links
// and what is on the calendar that is ours.
type runState struct {
	gid     uuid.UUID
	c       *Client
	conn    Connection
	res     *Result
	now     time.Time
	desired map[linkKey]Desired
	managed map[string]struct{}
	links   map[linkKey]Link
	remote  map[string]Event // our events on the calendar by event ID
	byKey   map[linkKey]Event
	// deleted holds the IDs of events this run already removed from the calendar.
	deleted map[string]struct{}
	// firstErr is the first per-event failure; one bad entry doesn't block the rest.
	firstErr error
}

func (r *Reconciler) run(ctx context.Context, gid uuid.UUID, c *Client, conn Connection, res *Result) error {
	st := &runState{gid: gid, c: c, conn: conn, res: res, now: r.opt.Now(), deleted: map[string]struct{}{}}
	if err := r.loadDesired(ctx, st); err != nil {
		return err
	}
	if err := r.loadState(ctx, st); err != nil {
		return err
	}
	if err := r.relink(ctx, st); err != nil {
		return err
	}
	if err := r.applyUpserts(ctx, st); err != nil {
		return err
	}
	if err := r.applyDeletes(ctx, st); err != nil {
		return err
	}
	if err := r.applyDuplicates(ctx, st); err != nil {
		return err
	}
	return st.firstErr
}

// loadDesired builds the desired set from every provider (step 1).
func (r *Reconciler) loadDesired(ctx context.Context, st *runState) error {
	st.desired = map[linkKey]Desired{}
	st.managed = map[string]struct{}{}
	for _, p := range r.providers {
		st.managed[p.SourceType()] = struct{}{}
		ds, err := p.Desired(ctx, st.gid, st.conn)
		if err != nil {
			return fmt.Errorf("reading %s sources: %w", p.SourceType(), err)
		}
		for _, d := range ds {
			st.desired[linkKey{d.SourceType, d.SourceID}] = d
		}
	}
	return nil
}

// loadState reads the current links and the calendar's events that are ours (steps 2, 3).
func (r *Reconciler) loadState(ctx context.Context, st *runState) error {
	linkList, err := r.svc.store.ListLinks(ctx, st.gid)
	if err != nil {
		return err
	}
	st.links = make(map[linkKey]Link, len(linkList))
	for _, l := range linkList {
		st.links[linkKey{l.SourceType, l.SourceID}] = l
	}

	remoteList, err := st.c.ListEvents(ctx, st.conn.CalendarID, ListEventsParams{
		PrivateExtendedProperty: OwnerProperty + "=" + OwnerValue,
	})
	if err != nil {
		return r.svc.ClassifyError(ctx, st.gid, err)
	}
	st.remote = make(map[string]Event, len(remoteList))
	st.byKey = map[linkKey]Event{}
	sort.Slice(remoteList, func(i, j int) bool { return remoteList[i].ID < remoteList[j].ID })
	for _, ev := range remoteList {
		if !ev.IsOurs() {
			continue // the server filter should guarantee this; never trust it alone
		}
		st.remote[ev.ID] = ev
		if k, ok := keyOf(ev); ok {
			if _, dup := st.byKey[k]; !dup {
				st.byKey[k] = ev
			}
		}
	}
	return nil
}

// relink rebuilds links from the calendar: an owned event of a managed type with no usable
// link is re-linked by its homebox_id instead of being duplicated. Hash "" forces one patch
// so the event content is checked against the source (step 4).
func (r *Reconciler) relink(ctx context.Context, st *runState) error {
	for k, ev := range st.byKey {
		if _, managedType := st.managed[k.typ]; !managedType {
			continue
		}
		if l, linked := st.links[k]; linked {
			if _, present := st.remote[l.EventID]; present {
				continue
			}
		}
		if err := r.svc.store.UpsertLink(ctx, st.gid, k.typ, k.id, ev.ID, "", st.now); err != nil {
			return err
		}
		st.links[k] = Link{GroupID: st.gid, SourceType: k.typ, SourceID: k.id, EventID: ev.ID}
		st.res.Relinked++
	}
	return nil
}

// soft records a per-event failure so one bad entry doesn't block the rest. Credential
// failures and cancellation stop the run.
func (r *Reconciler) soft(ctx context.Context, st *runState, err error) error {
	err = r.svc.ClassifyError(ctx, st.gid, err)
	if errors.Is(err, ErrBroken) || ctx.Err() != nil {
		return err
	}
	if st.firstErr == nil {
		st.firstErr = err
	}
	return nil
}

// applyUpserts inserts and patches events, in a stable order (step 5).
func (r *Reconciler) applyUpserts(ctx context.Context, st *runState) error {
	keys := make([]linkKey, 0, len(st.desired))
	for k := range st.desired {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].typ != keys[j].typ {
			return keys[i].typ < keys[j].typ
		}
		return keys[i].id.String() < keys[j].id.String()
	})
	for _, k := range keys {
		if err := r.upsertOne(ctx, st, k); err != nil {
			if stop := r.soft(ctx, st, err); stop != nil {
				return stop
			}
		}
	}
	return nil
}

func (r *Reconciler) upsertOne(ctx context.Context, st *runState, k linkKey) error {
	d := st.desired[k]
	l, linked := st.links[k]
	_, present := st.remote[l.EventID]

	insert := func() error {
		created, err := st.c.InsertEvent(ctx, st.conn.CalendarID, d.Event)
		if err != nil {
			return err
		}
		st.res.Inserted++
		return r.svc.store.UpsertLink(ctx, st.gid, k.typ, k.id, created.ID, d.Hash, st.now)
	}

	switch {
	case !linked || !present:
		return insert()
	case l.ContentHash == d.Hash:
		st.res.Unchanged++
		return nil
	}
	_, perr := st.c.PatchEvent(ctx, st.conn.CalendarID, l.EventID, d.Event)
	switch {
	case perr == nil:
		st.res.Patched++
		return r.svc.store.UpsertLink(ctx, st.gid, k.typ, k.id, l.EventID, d.Hash, st.now)
	case IsNotFound(perr):
		return insert() // deleted on the calendar since we listed: put it back
	default:
		return perr
	}
}

// applyDeletes handles links whose source is gone (or no longer wanted): delete the event,
// but only an event that is on the calendar and carries our marker (step 6).
func (r *Reconciler) applyDeletes(ctx context.Context, st *runState) error {
	for k, l := range st.links {
		if _, managedType := st.managed[k.typ]; !managedType {
			continue
		}
		if _, wanted := st.desired[k]; wanted {
			continue
		}
		if _, ours := st.remote[l.EventID]; ours {
			if err := st.c.DeleteEvent(ctx, st.conn.CalendarID, l.EventID); err != nil && !IsNotFound(err) {
				if stop := r.soft(ctx, st, err); stop != nil {
					return stop
				}
				continue // keep the link so the next run retries
			}
			st.deleted[l.EventID] = struct{}{}
			st.res.Deleted++
		}
		if err := r.svc.store.DeleteLink(ctx, st.gid, k.typ, k.id); err != nil {
			return err
		}
	}
	return nil
}

// applyDuplicates deletes owned events that no link points at (step 7): extra copies of a
// source left by an interrupted run or a lost links table, and copies whose source has since
// been deleted. Only events that carry our marker, parse to a source key of a type a
// provider manages, and are not the linked event for their key are removed; everything else
// on the calendar, including owned-looking events we can't attribute to a source, is left
// alone.
func (r *Reconciler) applyDuplicates(ctx context.Context, st *runState) error {
	links, err := r.svc.store.ListLinks(ctx, st.gid)
	if err != nil {
		return err
	}
	linked := make(map[string]struct{}, len(links))
	for _, l := range links {
		linked[l.EventID] = struct{}{}
	}
	ids := make([]string, 0, len(st.remote))
	for id := range st.remote {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, gone := st.deleted[id]; gone {
			continue
		}
		if _, ok := linked[id]; ok {
			continue
		}
		k, ok := keyOf(st.remote[id])
		if !ok {
			continue
		}
		if _, managedType := st.managed[k.typ]; !managedType {
			continue
		}
		if err := st.c.DeleteEvent(ctx, st.conn.CalendarID, id); err != nil {
			if IsNotFound(err) {
				continue
			}
			if stop := r.soft(ctx, st, err); stop != nil {
				return stop
			}
			continue
		}
		st.deleted[id] = struct{}{}
		st.res.Deleted++
	}
	return nil
}

// keyOf reads the source a Homebox event was made from out of its private properties.
func keyOf(ev Event) (linkKey, bool) {
	if ev.ExtendedProperties == nil {
		return linkKey{}, false
	}
	p := ev.ExtendedProperties.Private
	id, err := uuid.Parse(p[IDProperty])
	if err != nil || p[TypeProperty] == "" {
		return linkKey{}, false
	}
	return linkKey{p[TypeProperty], id}, true
}

// ReconcileAll reconciles every group that has a usable connection with a calendar chosen.
// Failures are logged and recorded per group; one group failing doesn't stop the others.
func (r *Reconciler) ReconcileAll(ctx context.Context) {
	if r == nil || !r.svc.Enabled() {
		return
	}
	conns, err := r.svc.store.ListConnections(ctx)
	if err != nil {
		log.Err(err).Msg("listing google calendar connections failed")
		return
	}
	for _, c := range conns {
		if c.Broken || c.CalendarID == "" {
			continue
		}
		r.runOne(ctx, c.GroupID)
		if ctx.Err() != nil {
			return
		}
	}
}

func (r *Reconciler) runOne(ctx context.Context, gid uuid.UUID) {
	res, err := r.Reconcile(ctx, gid)
	switch {
	case err == nil:
		if res.Inserted+res.Patched+res.Deleted+res.Relinked > 0 {
			log.Info().Str("group", gid.String()).Interface("result", res).Msg("google calendar synced")
		}
	case errors.Is(err, ErrNotConnected), errors.Is(err, ErrCalendarNotSet):
		// nothing to do
	default:
		log.Warn().Err(err).Str("group", gid.String()).Msg("google calendar sync failed")
	}
}

// Enqueue asks for a debounced reconcile of the group. It is safe for concurrent use, never
// blocks, and does nothing when Google Calendar isn't configured. If the queue is full the
// request is dropped; the periodic ReconcileAll picks the change up.
func (r *Reconciler) Enqueue(gid uuid.UUID) {
	if r == nil || !r.svc.Enabled() {
		return
	}
	select {
	case r.queue <- gid:
	default:
		log.Warn().Str("group", gid.String()).Msg("google calendar sync queue full; relying on the periodic sync")
	}
}

// Run is the single goroutine that drains the queue: a group is reconciled once Debounce has
// passed since its last request. It returns when ctx is cancelled (register it with the
// graceful runner so it stops on shutdown).
func (r *Reconciler) Run(ctx context.Context) error {
	pending := map[uuid.UUID]time.Time{}
	for {
		var next time.Time
		for _, due := range pending {
			if next.IsZero() || due.Before(next) {
				next = due
			}
		}
		var timer *time.Timer
		var fire <-chan time.Time
		if !next.IsZero() {
			timer = time.NewTimer(max(0, time.Until(next)))
			fire = timer.C
		}

		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return nil
		case gid := <-r.queue:
			pending[gid] = time.Now().Add(r.opt.Debounce)
		case <-fire:
			now := time.Now()
			for gid, due := range pending {
				if !due.After(now) {
					delete(pending, gid)
					r.runOne(ctx, gid)
				}
			}
		}
		if timer != nil {
			timer.Stop()
		}
	}
}
