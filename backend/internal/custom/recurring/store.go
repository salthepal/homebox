package recurring

import (
	"context"
	"time"

	"github.com/google/uuid"

	xent "github.com/sysadminsmedia/homebox/backend/internal/custom/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/ent/xmaintenanceschedule"
)

// Store persists schedules. Every method is scoped by group.
type Store struct{ ent *xent.Client }

// NewStore wraps the custom ent client.
func NewStore(c *xent.Client) *Store { return &Store{ent: c} }

func toSchedule(r *xent.XMaintenanceSchedule) Schedule {
	s := Schedule{
		ID: r.ID, GroupID: r.GroupID, EntityID: r.EntityID, Name: r.Name, Description: r.Description,
		EstCost: r.EstCost, IntervalN: r.IntervalN, IntervalUnit: string(r.IntervalUnit), Anchor: string(r.Anchor),
		AnchorDate: day(r.AnchorDate), NextDate: day(r.NextDate), CurrentEntryID: r.CurrentEntryID,
		Active: r.Active, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if r.LastCompletedDate != nil {
		t := day(*r.LastCompletedDate)
		s.LastCompletedDate = &t
	}
	return s
}

func (st *Store) create(ctx context.Context, gid uuid.UUID, in Input) (Schedule, error) {
	active := in.Active == nil || *in.Active
	r, err := st.ent.XMaintenanceSchedule.Create().
		SetGroupID(gid).SetEntityID(in.EntityID).SetName(in.Name).SetDescription(in.Description).
		SetNillableEstCost(in.EstCost).SetIntervalN(in.IntervalN).
		SetIntervalUnit(xmaintenanceschedule.IntervalUnit(in.IntervalUnit)).
		SetAnchor(xmaintenanceschedule.Anchor(in.Anchor)).
		SetAnchorDate(day(in.NextDate)).SetNextDate(day(in.NextDate)).SetActive(active).
		Save(ctx)
	if err != nil {
		return Schedule{}, err
	}
	return toSchedule(r), nil
}

func (st *Store) get(ctx context.Context, gid, id uuid.UUID) (Schedule, error) {
	r, err := st.ent.XMaintenanceSchedule.Query().
		Where(xmaintenanceschedule.ID(id), xmaintenanceschedule.GroupID(gid)).Only(ctx)
	if xent.IsNotFound(err) {
		return Schedule{}, ErrNotFound
	}
	if err != nil {
		return Schedule{}, err
	}
	return toSchedule(r), nil
}

// list returns the group's schedules (optionally one item's), soonest due first.
func (st *Store) list(ctx context.Context, gid uuid.UUID, entityID *uuid.UUID, activeOnly bool) ([]Schedule, error) {
	q := st.ent.XMaintenanceSchedule.Query().Where(xmaintenanceschedule.GroupID(gid))
	if entityID != nil {
		q.Where(xmaintenanceschedule.EntityID(*entityID))
	}
	if activeOnly {
		q.Where(xmaintenanceschedule.Active(true))
	}
	rows, err := q.Order(xent.Asc(xmaintenanceschedule.FieldNextDate), xent.Asc(xmaintenanceschedule.FieldName),
		xent.Asc(xmaintenanceschedule.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Schedule, len(rows))
	for i, r := range rows {
		out[i] = toSchedule(r)
	}
	return out, nil
}

// replace writes the editable fields. A changed next date, interval or anchor restarts a
// fixed series from the new next date.
func (st *Store) replace(ctx context.Context, cur Schedule, in Input) error {
	u := st.ent.XMaintenanceSchedule.Update().
		Where(xmaintenanceschedule.ID(cur.ID), xmaintenanceschedule.GroupID(cur.GroupID)).
		SetEntityID(in.EntityID).SetName(in.Name).SetDescription(in.Description).
		SetIntervalN(in.IntervalN).SetIntervalUnit(xmaintenanceschedule.IntervalUnit(in.IntervalUnit)).
		SetAnchor(xmaintenanceschedule.Anchor(in.Anchor)).SetNextDate(day(in.NextDate))
	if in.EstCost != nil {
		u.SetEstCost(*in.EstCost)
	} else {
		u.ClearEstCost()
	}
	if in.Active != nil {
		u.SetActive(*in.Active)
	}
	if !day(in.NextDate).Equal(cur.NextDate) || in.IntervalN != cur.IntervalN ||
		in.IntervalUnit != cur.IntervalUnit || in.Anchor != cur.Anchor {
		u.SetAnchorDate(day(in.NextDate))
	}
	n, err := u.Save(ctx)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func (st *Store) delete(ctx context.Context, gid, id uuid.UUID) error {
	n, err := st.ent.XMaintenanceSchedule.Delete().
		Where(xmaintenanceschedule.ID(id), xmaintenanceschedule.GroupID(gid)).Exec(ctx)
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// claim records a newly created open entry, only if the schedule still has none. false means
// someone else got there first (the caller removes its own entry).
func (st *Store) claim(ctx context.Context, s Schedule, entryID uuid.UUID) (bool, error) {
	n, err := st.ent.XMaintenanceSchedule.Update().
		Where(xmaintenanceschedule.ID(s.ID), xmaintenanceschedule.GroupID(s.GroupID),
			xmaintenanceschedule.CurrentEntryIDIsNil(), xmaintenanceschedule.Active(true)).
		SetCurrentEntryID(entryID).Save(ctx)
	return n == 1, err
}

// advance moves the schedule to next, dropping the current entry, only if the current entry is
// still `from` (compare-and-swap against a concurrent advance). done, when set, is recorded as
// the last completion.
func (st *Store) advance(ctx context.Context, s Schedule, from *uuid.UUID, next time.Time, done *time.Time) (bool, error) {
	u := st.ent.XMaintenanceSchedule.Update().
		Where(xmaintenanceschedule.ID(s.ID), xmaintenanceschedule.GroupID(s.GroupID))
	if from != nil {
		u.Where(xmaintenanceschedule.CurrentEntryID(*from))
	} else {
		u.Where(xmaintenanceschedule.CurrentEntryIDIsNil())
	}
	u.SetNextDate(day(next)).ClearCurrentEntryID()
	if done != nil {
		u.SetLastCompletedDate(day(*done))
	}
	n, err := u.Save(ctx)
	return n == 1, err
}

// release forgets the current entry without moving the date (the entry was removed by us).
func (st *Store) release(ctx context.Context, s Schedule) error {
	_, err := st.ent.XMaintenanceSchedule.Update().
		Where(xmaintenanceschedule.ID(s.ID), xmaintenanceschedule.GroupID(s.GroupID)).
		ClearCurrentEntryID().Save(ctx)
	return err
}

// groupIDs lists the groups that have any schedule.
func (st *Store) groupIDs(ctx context.Context) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := st.ent.XMaintenanceSchedule.Query().Unique(true).
		Select(xmaintenanceschedule.FieldGroupID).Scan(ctx, &ids)
	return ids, err
}

func (st *Store) deleteGroup(ctx context.Context, gid uuid.UUID) (int, error) {
	return st.ent.XMaintenanceSchedule.Delete().Where(xmaintenanceschedule.GroupID(gid)).Exec(ctx)
}
