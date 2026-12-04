package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	xapi "github.com/sysadminsmedia/homebox/backend/internal/custom/api"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/gcal"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/xtest"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/web/mid"
)

// X6: project steps with a due date are in the ICS feed, mapped like Google Calendar sync.

// withProjects mounts the projects routes too (newIcsEnv only wires the feed).
func withProjects(t *testing.T, e *icsEnv) {
	t.Helper()
	dialect := "sqlite3"
	if xtest.IsPostgres() {
		dialect = "postgres"
	}
	e.deps.Projects = newProjectsService(e.a, e.deps.Ent, e.a.db.Sql(), dialect)
	r := chi.NewRouter()
	mountCustomRoutes(e.a, r, errchain.New(mid.Errors(zerolog.Nop())), e.deps)
	e.r = r
}

// jsonDo sends an authenticated JSON request and returns the decoded {"id"} of the response.
func (e icsEnv) jsonDo(t *testing.T, method, path string, body any, want int) string {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, "/api/v1/x"+path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.token)
	rec := httptest.NewRecorder()
	e.r.ServeHTTP(rec, req)
	require.Equal(t, want, rec.Code, rec.Body.String())
	var out struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out.ID
}

func day(d time.Time) string    { return d.Format("2006-01-02") }
func icsDay(d time.Time) string { return d.Format("20060102") }

func TestCustomIcsFeedProjectSteps(t *testing.T) {
	e := newIcsEnv(t, nil, func(d *xapi.Deps) { d.IcsSteps = gcal.EntStepLister{Ent: d.Ent} })
	withProjects(t, &e)
	ctx := context.Background()
	today := time.Now().UTC().Truncate(24 * time.Hour)
	soon, later := today.AddDate(0, 0, 10), today.AddDate(0, 1, 0)

	item, err := e.a.repos.Entities.Create(ctx, e.gid, repo.EntityCreate{Name: "Wall", Quantity: 1})
	require.NoError(t, err)

	pid := e.jsonDo(t, http.MethodPost, "/projects", map[string]any{"name": "Kitchen"}, http.StatusCreated)
	step := func(title string, due *time.Time, extra map[string]any) string {
		b := map[string]any{"title": title}
		if due != nil {
			b["due_date"] = day(*due)
		}
		for k, v := range extra {
			b[k] = v
		}
		return e.jsonDo(t, http.MethodPost, "/projects/"+pid+"/steps", b, http.StatusCreated)
	}
	step("Paint", &soon, map[string]any{"est_cost": 40})
	done := step("Buy paint", &soon, nil)
	logged := step("Patch wall", &later, map[string]any{"entity_id": item.ID.String()})
	step("Skip me", &soon, map[string]any{"status": "skipped"})
	step("No date", nil, nil)
	old := today.AddDate(-2, 0, 0)
	oldDone := step("Ancient", &old, nil)
	far := today.AddDate(3, 0, 0)
	step("Far future", &far, nil)
	e.jsonDo(t, http.MethodPost, "/projects/"+pid+"/steps/"+done+"/complete", map[string]any{}, http.StatusOK)
	e.jsonDo(t, http.MethodPost, "/projects/"+pid+"/steps/"+oldDone+"/complete", map[string]any{}, http.StatusOK)
	e.jsonDo(t, http.MethodPost, "/projects/"+pid+"/steps/"+logged+"/complete",
		map[string]any{"log_as_maintenance": true, "date": day(today)}, http.StatusOK)

	cancelled := e.jsonDo(t, http.MethodPost, "/projects", map[string]any{"name": "Shed"}, http.StatusCreated)
	e.jsonDo(t, http.MethodPost, "/projects/"+cancelled+"/steps", map[string]any{"title": "Build", "due_date": day(soon)}, http.StatusCreated)
	e.jsonDo(t, http.MethodPut, "/projects/"+cancelled, map[string]any{"name": "Shed", "status": "cancelled"}, http.StatusOK)

	path, _ := e.feedPath(t)
	rec := e.do(http.MethodGet, path, false)
	require.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	got := summaries(body)
	assert.ElementsMatch(t, []string{
		"📋 Kitchen: Paint",
		"✅ Kitchen: Buy paint",
		"✅ Wall: Patch wall", // the logged maintenance entry, not a second step event
	}, got, body)
	assert.Contains(t, body, "DTSTART;VALUE=DATE:"+icsDay(soon)+"\r\n")
	assert.Contains(t, body, `Estimated cost: $40.00`)
	assert.Equal(t, 1, strings.Count(body, "BEGIN:VALARM"), "only the open step has a reminder")
	stepID := func(id string) string { return "UID:project_step-" + id + "@homebox" }
	assert.Contains(t, body, stepID(done))
	etag := rec.Header().Get("ETag")

	// A step change changes the ETag.
	assert.Equal(t, http.StatusNotModified, e.get(path, map[string]string{"If-None-Match": etag}).Code)
	paint := e.jsonDo(t, http.MethodPost, "/projects/"+pid+"/steps", map[string]any{"title": "Prime", "due_date": day(soon)}, http.StatusCreated)
	rec = e.get(path, map[string]string{"If-None-Match": etag})
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, summaries(rec.Body.String()), "📋 Kitchen: Prime")
	assert.Contains(t, rec.Body.String(), stepID(paint))

	// The group's Google Calendar options apply to the feed too.
	gs := gcal.NewStore(e.deps.Ent)
	require.NoError(t, gs.SaveConnection(ctx, e.gid, uuid.New(), "a@example.com", []byte("x")))
	f := false
	require.NoError(t, gs.UpdateSettings(ctx, e.gid, gcal.SettingsUpdate{IncludeProjectSteps: &f}))
	got = summaries(e.do(http.MethodGet, path, false).Body.String())
	assert.Equal(t, []string{"✅ Wall: Patch wall"}, got, "include_project_steps=false drops step events")

	tr := true
	require.NoError(t, gs.UpdateSettings(ctx, e.gid, gcal.SettingsUpdate{IncludeProjectSteps: &tr, IncludeCompleted: &f}))
	got = summaries(e.do(http.MethodGet, path, false).Body.String())
	assert.ElementsMatch(t, []string{"📋 Kitchen: Paint", "📋 Kitchen: Prime"}, got, "include_completed=false drops ✅ events")
}

func TestCustomIcsFeedStepsShareTheCap(t *testing.T) {
	e := newIcsEnv(t, nil, func(d *xapi.Deps) {
		d.IcsSteps = gcal.EntStepLister{Ent: d.Ent}
		d.IcsFeedLimit = 3
	})
	withProjects(t, &e)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	sched := today.AddDate(0, 0, 5)
	e.addEntry(t, e.gid, "Furnace", "Filter", &sched, nil)

	pid := e.jsonDo(t, http.MethodPost, "/projects", map[string]any{"name": "P"}, http.StatusCreated)
	for i, off := range []int{1, 300, 2, 600} {
		d := today.AddDate(0, 0, off)
		e.jsonDo(t, http.MethodPost, "/projects/"+pid+"/steps", map[string]any{"title": string(rune('a' + i)), "due_date": day(d)}, http.StatusCreated)
	}
	path, _ := e.feedPath(t)
	got := summaries(e.do(http.MethodGet, path, false).Body.String())
	assert.ElementsMatch(t, []string{"🔧 Furnace: Filter", "📋 P: a", "📋 P: c"}, got, "maintenance first, then the steps nearest today")
}
