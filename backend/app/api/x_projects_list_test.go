package main

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	xapi "github.com/sysadminsmedia/homebox/backend/internal/custom/api"
)

// X7: GET /projects query parameters.
func TestCustomProjectsListQuery(t *testing.T) {
	e := newProjectsEnv(t)
	item := e.createItem(e.gidA, "Furnace")
	a := e.createProject(e.tokA, map[string]any{"name": "Alpha furnace", "status": "planning", "priority": 1})
	e.addStep(e.tokA, a.ID, map[string]any{"title": "one", "est_cost": 5})
	e.addStep(e.tokA, a.ID, map[string]any{"title": "two", "est_cost": 7})
	e.createProject(e.tokA, map[string]any{"name": "Beta", "status": "in_progress", "priority": 3,
		"entity_ids": []string{item.String()}})
	e.createProject(e.tokA, map[string]any{"name": "Gamma", "status": "done"})

	list := func(q url.Values) []xapi.ProjectDTO {
		t.Helper()
		rec := e.do(http.MethodGet, "/projects?"+q.Encode(), e.tokA, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		return decodeBody[[]xapi.ProjectDTO](t, rec)
	}
	names := func(ps []xapi.ProjectDTO) []string {
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.Name
		}
		return out
	}

	assert.Equal(t, []string{"Beta", "Alpha furnace"}, names(list(url.Values{"status": {"planning", "in_progress"}})), "repeatable")
	assert.Equal(t, []string{"Beta", "Alpha furnace"}, names(list(url.Values{"status": {"planning,in_progress"}})), "comma-separated")
	assert.Equal(t, []string{"Alpha furnace"}, names(list(url.Values{"q": {"FURN"}})))
	assert.Equal(t, []string{"Beta"}, names(list(url.Values{"entity_id": {item.String()}})))
	assert.Equal(t, []string{"Alpha furnace", "Beta", "Gamma"}, names(list(url.Values{"sort": {"name"}})))
	assert.Equal(t, []string{"Beta", "Alpha furnace", "Gamma"}, names(list(url.Values{"sort": {"priority"}})))

	light := list(url.Values{"include_steps": {"false"}, "q": {"alpha"}})
	require.Len(t, light, 1)
	assert.Empty(t, light[0].Steps)
	assert.NotNil(t, light[0].Steps, `"steps": [] rather than null`)
	assert.Equal(t, 2, light[0].Progress.Total, "counts still cover every step")
	assert.InDelta(t, 12, light[0].EstCostTotal, 0.001)
	assert.Len(t, list(url.Values{"q": {"alpha"}})[0].Steps, 2)

	for _, q := range []url.Values{
		{"status": {"bogus"}},
		{"sort": {"random"}},
		{"entity_id": {"not-a-uuid"}},
		{"include_steps": {"maybe"}},
	} {
		rec := e.do(http.MethodGet, "/projects?"+q.Encode(), e.tokA, nil)
		assert.Equal(t, http.StatusBadRequest, rec.Code, "%v: %s", q, rec.Body.String())
	}

	// Other groups never match, whatever the filter.
	rec := e.do(http.MethodGet, "/projects?entity_id="+item.String(), e.tokB, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, decodeBody[[]xapi.ProjectDTO](t, rec))
}
