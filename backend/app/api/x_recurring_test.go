package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	xapi "github.com/sysadminsmedia/homebox/backend/internal/custom/api"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
	"github.com/sysadminsmedia/homebox/backend/internal/web/mid"
)

// X8: recurring maintenance schedules keep exactly one open upstream scheduled entry.

const (
	pathRecurring = "/recurring"
	jIntervalN    = "interval_n"
	jIntervalUnit = "interval_unit"
)

func newRecurringEnv(t *testing.T) *projectsEnv {
	t.Helper()
	e := newProjectsEnv(t)
	e.deps.Recurring = newRecurringService(e.a, e.deps.Ent)
	r := chi.NewRouter()
	mountCustomRoutes(e.a, r, errchain.New(mid.Errors(zerolog.Nop())), e.deps)
	e.router = r
	return e
}

func (e *projectsEnv) createSchedule(token string, body map[string]any) xapi.RecurringDTO {
	e.t.Helper()
	rec := e.do(http.MethodPost, pathRecurring, token, body)
	require.Equal(e.t, http.StatusCreated, rec.Code, rec.Body.String())
	return decodeBody[xapi.RecurringDTO](e.t, rec)
}

func (e *projectsEnv) getSchedule(token string, id uuid.UUID) xapi.RecurringDTO {
	e.t.Helper()
	rec := e.do(http.MethodGet, fmt.Sprintf("/recurring/%s", id), token, nil)
	require.Equal(e.t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeBody[xapi.RecurringDTO](e.t, rec)
}

// openEntries are the item's maintenance entries that aren't completed.
func (e *projectsEnv) openEntries(gid, itemID uuid.UUID) []repo.MaintenanceEntryWithDetails {
	e.t.Helper()
	var out []repo.MaintenanceEntryWithDetails
	for _, m := range e.maintenance(gid, itemID) {
		if m.CompletedDate.Time().IsZero() {
			out = append(out, m)
		}
	}
	return out
}

// complete marks an upstream entry done on the given day, like the item's maintenance page.
func (e *projectsEnv) complete(gid uuid.UUID, m repo.MaintenanceEntryWithDetails, done time.Time) {
	e.t.Helper()
	_, err := e.a.repos.MaintEntry.Update(context.Background(), gid, m.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(done),
		ScheduledDate: m.ScheduledDate,
		Name:          m.Name,
		Description:   m.Description,
		Cost:          m.Cost,
	})
	require.NoError(e.t, err)
}

func scheduleBody(item uuid.UUID, next string, extra map[string]any) map[string]any {
	b := map[string]any{
		jEntityID:     item,
		"name":        "Replace filter",
		jIntervalN:    3,
		jIntervalUnit: "month",
		"next_date":   next,
	}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func TestCustomRecurringLifecycle(t *testing.T) {
	e := newRecurringEnv(t)
	ctx := context.Background()
	item := e.createItem(e.gidA, "Furnace")

	s := e.createSchedule(e.tokA, scheduleBody(item, "2027-01-31", map[string]any{
		"description": "16x25x1", jEstCost: 25,
	}))
	assert.Equal(t, "Furnace", s.EntityName)
	assert.Equal(t, "every 3 months", s.Summary)
	assert.Equal(t, "completion", s.Anchor)
	assert.Equal(t, "2027-01-31", s.NextDate)
	assert.True(t, s.Active)
	require.NotNil(t, s.CurrentEntryID)

	open := e.openEntries(e.gidA, item)
	require.Len(t, open, 1, "create makes exactly one scheduled entry")
	assert.Equal(t, *s.CurrentEntryID, open[0].ID)
	assert.Equal(t, "Replace filter", open[0].Name)
	assert.Equal(t, "2027-01-31", open[0].ScheduledDate.Time().Format("2006-01-02"))
	assert.Contains(t, open[0].Description, "16x25x1")
	assert.Contains(t, open[0].Description, "Recurring: every 3 months")
	assert.InDelta(t, 25.0, open[0].Cost, 0.001)

	// Ensuring again changes nothing.
	require.NoError(t, e.deps.Recurring.Ensure(ctx, e.gidA))
	require.Len(t, e.openEntries(e.gidA, item), 1)

	// Completing the entry: concurrent passes (hook queue + hourly) create the next one once.
	e.complete(e.gidA, open[0], time.Date(2027, 2, 3, 0, 0, 0, 0, time.UTC))
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, e.deps.Recurring.Ensure(ctx, e.gidA))
		}()
	}
	wg.Wait()
	open = e.openEntries(e.gidA, item)
	require.Len(t, open, 1)
	assert.Equal(t, "2027-05-03", open[0].ScheduledDate.Time().Format("2006-01-02"), "counted from completion")
	assert.Len(t, e.maintenance(e.gidA, item), 2, "the completed entry stays as history")
	s = e.getSchedule(e.tokA, s.ID)
	assert.Equal(t, "2027-05-03", s.NextDate)
	require.NotNil(t, s.LastCompletedDate)
	assert.Equal(t, "2027-02-03", *s.LastCompletedDate)
	assert.Equal(t, open[0].ID, *s.CurrentEntryID)

	// Skip moves on one interval and replaces the open entry.
	rec := e.do(http.MethodPost, fmt.Sprintf("/recurring/%s/skip", s.ID), e.tokA, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	s = decodeBody[xapi.RecurringDTO](t, rec)
	assert.Equal(t, "2027-08-03", s.NextDate)
	open = e.openEntries(e.gidA, item)
	require.Len(t, open, 1)
	assert.Equal(t, "2027-08-03", open[0].ScheduledDate.Time().Format("2006-01-02"))

	// Update replaces the open entry with the new values.
	rec = e.do(http.MethodPut, fmt.Sprintf("/recurring/%s", s.ID), e.tokA,
		scheduleBody(item, "2027-09-01", map[string]any{"name": "Swap filter", jIntervalN: 1, jIntervalUnit: "year"}))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	s = decodeBody[xapi.RecurringDTO](t, rec)
	assert.Equal(t, "every year", s.Summary)
	open = e.openEntries(e.gidA, item)
	require.Len(t, open, 1)
	assert.Equal(t, "Swap filter", open[0].Name)
	assert.Equal(t, "2027-09-01", open[0].ScheduledDate.Time().Format("2006-01-02"))

	// Pausing removes the open entry; resuming brings it back.
	rec = e.do(http.MethodPut, fmt.Sprintf("/recurring/%s", s.ID), e.tokA,
		scheduleBody(item, "2027-09-01", map[string]any{"name": "Swap filter", "active": false}))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.False(t, decodeBody[xapi.RecurringDTO](t, rec).Active)
	assert.Empty(t, e.openEntries(e.gidA, item))
	rec = e.do(http.MethodPut, fmt.Sprintf("/recurring/%s", s.ID), e.tokA,
		scheduleBody(item, "2027-09-01", map[string]any{"name": "Swap filter", "active": true}))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, e.openEntries(e.gidA, item), 1)

	// Someone deletes the open entry by hand: treated as a skip (the pause and resume bodies
	// above went back to every 3 months).
	open = e.openEntries(e.gidA, item)
	require.NoError(t, e.a.repos.MaintEntry.Delete(ctx, e.gidA, open[0].ID))
	require.NoError(t, e.deps.Recurring.Ensure(ctx, e.gidA))
	open = e.openEntries(e.gidA, item)
	require.Len(t, open, 1)
	assert.Equal(t, "2027-12-01", open[0].ScheduledDate.Time().Format("2006-01-02"))

	// Lists: all, by item.
	rec = e.do(http.MethodGet, pathRecurring, e.tokA, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Len(t, decodeBody[[]xapi.RecurringDTO](t, rec), 1)
	rec = e.do(http.MethodGet, pathRecurring+"?entity_id="+uuid.NewString(), e.tokA, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, "[]", rec.Body.String())

	// Delete with keep_entry keeps the open entry; without, it goes.
	rec = e.do(http.MethodDelete, fmt.Sprintf("/recurring/%s?keep_entry=true", s.ID), e.tokA, nil)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	assert.Len(t, e.openEntries(e.gidA, item), 1)
	assert.Equal(t, http.StatusNotFound, e.do(http.MethodGet, fmt.Sprintf("/recurring/%s", s.ID), e.tokA, nil).Code)

	s2 := e.createSchedule(e.tokA, scheduleBody(item, "2027-03-01", nil))
	assert.Len(t, e.openEntries(e.gidA, item), 2)
	rec = e.do(http.MethodDelete, fmt.Sprintf("/recurring/%s", s2.ID), e.tokA, nil)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	assert.Len(t, e.openEntries(e.gidA, item), 1)
}

func TestCustomRecurringFixedAnchorMonthEnd(t *testing.T) {
	e := newRecurringEnv(t)
	ctx := context.Background()
	item := e.createItem(e.gidA, "Smoke alarm")

	s := e.createSchedule(e.tokA, scheduleBody(item, "2027-01-31", map[string]any{
		jIntervalN: 1, "anchor": "fixed",
	}))
	// Done late (Feb 2): a fixed series moves to the next date of the series after both the
	// due date and the completion, clamped to February's end.
	open := e.openEntries(e.gidA, item)
	require.Len(t, open, 1)
	e.complete(e.gidA, open[0], time.Date(2027, 2, 2, 0, 0, 0, 0, time.UTC))
	require.NoError(t, e.deps.Recurring.Ensure(ctx, e.gidA))
	assert.Equal(t, "2027-02-28", e.getSchedule(e.tokA, s.ID).NextDate)

	// The series doesn't drift: after February comes March 31.
	open = e.openEntries(e.gidA, item)
	require.Len(t, open, 1)
	e.complete(e.gidA, open[0], time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC))
	require.NoError(t, e.deps.Recurring.Ensure(ctx, e.gidA))
	assert.Equal(t, "2027-03-31", e.getSchedule(e.tokA, s.ID).NextDate)
}

func TestCustomRecurringItemDeletedSweep(t *testing.T) {
	e := newRecurringEnv(t)
	ctx := context.Background()
	item := e.createItem(e.gidA, "Old fridge")
	keep := e.createItem(e.gidA, "New fridge")
	s := e.createSchedule(e.tokA, scheduleBody(item, "2027-01-01", nil))
	paused := e.createSchedule(e.tokA, scheduleBody(item, "2027-01-01", map[string]any{"active": false}))
	kept := e.createSchedule(e.tokA, scheduleBody(keep, "2027-01-01", nil))

	require.NoError(t, e.a.repos.Entities.DeleteByGroup(ctx, e.gidA, item))
	require.NoError(t, e.deps.Recurring.EnsureAll(ctx))

	for _, id := range []uuid.UUID{s.ID, paused.ID} {
		assert.Equal(t, http.StatusNotFound, e.do(http.MethodGet, fmt.Sprintf("/recurring/%s", id), e.tokA, nil).Code)
	}
	e.getSchedule(e.tokA, kept.ID)
	assert.Len(t, e.openEntries(e.gidA, keep), 1)
}

func TestCustomRecurringCrossGroupAndValidation(t *testing.T) {
	e := newRecurringEnv(t)
	itemA := e.createItem(e.gidA, "A's boiler")
	itemB := e.createItem(e.gidB, "B's boiler")
	s := e.createSchedule(e.tokA, scheduleBody(itemA, "2027-01-01", nil))

	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, fmt.Sprintf("/recurring/%s", s.ID), nil},
		{http.MethodPut, fmt.Sprintf("/recurring/%s", s.ID), scheduleBody(itemB, "2027-01-01", nil)},
		{http.MethodDelete, fmt.Sprintf("/recurring/%s", s.ID), nil},
		{http.MethodPost, fmt.Sprintf("/recurring/%s/skip", s.ID), nil},
	} {
		rec := e.do(tc.method, tc.path, e.tokB, tc.body)
		assert.Equal(t, http.StatusNotFound, rec.Code, "%s %s -> %s", tc.method, tc.path, rec.Body.String())
	}
	rec := e.do(http.MethodGet, pathRecurring, e.tokB, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, "[]", rec.Body.String())
	// B can't schedule maintenance on A's item.
	rec = e.do(http.MethodPost, pathRecurring, e.tokB, scheduleBody(itemA, "2027-01-01", nil))
	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Equal(t, "2027-01-01", e.getSchedule(e.tokA, s.ID).NextDate)
	assert.Len(t, e.openEntries(e.gidA, itemA), 1)

	for name, body := range map[string]any{
		"no name":       scheduleBody(itemA, "2027-01-01", map[string]any{"name": " "}),
		"zero interval": scheduleBody(itemA, "2027-01-01", map[string]any{jIntervalN: 0}),
		"huge interval": scheduleBody(itemA, "2027-01-01", map[string]any{jIntervalN: 1000}),
		"bad unit":      scheduleBody(itemA, "2027-01-01", map[string]any{jIntervalUnit: "fortnight"}),
		"bad anchor":    scheduleBody(itemA, "2027-01-01", map[string]any{"anchor": "lunar"}),
		"no date":       scheduleBody(itemA, "", nil),
		"bad date":      scheduleBody(itemA, "01/02/2027", nil),
		"negative cost": scheduleBody(itemA, "2027-01-01", map[string]any{jEstCost: -1}),
		"no item":       scheduleBody(uuid.Nil, "2027-01-01", nil),
		"unknown field": scheduleBody(itemA, "2027-01-01", map[string]any{"every": "day"}),
		"not json":      "{",
	} {
		rec := e.do(http.MethodPost, pathRecurring, e.tokA, body)
		assert.Equal(t, http.StatusBadRequest, rec.Code, "%s: %s", name, rec.Body.String())
	}
	assert.Equal(t, http.StatusBadRequest, e.do(http.MethodGet, pathRecurring+"?entity_id=nope", e.tokA, nil).Code)
	assert.Equal(t, http.StatusBadRequest,
		e.do(http.MethodDelete, fmt.Sprintf("/recurring/%s?keep_entry=maybe", s.ID), e.tokA, nil).Code)
	assert.Equal(t, http.StatusUnauthorized, e.do(http.MethodGet, pathRecurring, "", nil).Code)
	assert.Len(t, e.openEntries(e.gidA, itemA), 1, "nothing invalid created an entry")
}
