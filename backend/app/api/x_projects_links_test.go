package main

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	xapi "github.com/sysadminsmedia/homebox/backend/internal/custom/api"
)

// listProjects returns every project visible to token.
func (e *projectsEnv) listProjects(token string) []xapi.ProjectDTO {
	e.t.Helper()
	rec := e.do(http.MethodGet, pathProjects, token, nil)
	require.Equal(e.t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeInto[[]xapi.ProjectDTO](e.t, rec)
}

// Issue #14: entity_ids is accepted on project create and update.
func TestCustomProjectsEntityIDsOnCreateAndUpdate(t *testing.T) {
	e := newProjectsEnv(t)
	house := e.createItem(e.gidA, "Whole House")
	garage := e.createItem(e.gidA, "Garage")
	path := func(id uuid.UUID) string { return fmt.Sprintf("/projects/%s", id) }

	// Create links the items in the same request.
	p := e.createProject(e.tokA, map[string]any{"name": "Backyard art", jEntityIDs: []uuid.UUID{house}})
	assert.Equal(t, []uuid.UUID{house}, p.EntityIDs)
	require.Len(t, p.Entities, 1)
	assert.Equal(t, "Whole House", p.Entities[0].Name)

	rec := e.do(http.MethodGet, fmt.Sprintf("/entities/%s/projects", house), e.tokA, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	byEntity := decodeInto[[]xapi.ProjectDTO](t, rec)
	require.Len(t, byEntity, 1)
	assert.Equal(t, p.ID, byEntity[0].ID)

	// Update without entity_ids (and with null) keeps the links.
	for _, body := range []map[string]any{
		{"name": "Backyard art & styling"},
		{"name": "Backyard art & styling", jEntityIDs: nil},
	} {
		rec = e.do(http.MethodPut, path(p.ID), e.tokA, body)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, []uuid.UUID{house}, decodeInto[xapi.ProjectDTO](t, rec).EntityIDs)
	}

	// Update with a list replaces the links; [] clears them.
	rec = e.do(http.MethodPut, path(p.ID), e.tokA,
		map[string]any{"name": "Backyard art & styling", jEntityIDs: []uuid.UUID{house, garage}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.ElementsMatch(t, []uuid.UUID{house, garage}, decodeInto[xapi.ProjectDTO](t, rec).EntityIDs)

	rec = e.do(http.MethodPut, path(p.ID), e.tokA,
		map[string]any{"name": "Backyard art & styling", jEntityIDs: []uuid.UUID{}})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Empty(t, decodeInto[xapi.ProjectDTO](t, rec).EntityIDs)
	assert.Empty(t, e.getProject(e.tokA, p.ID).EntityIDs)

	// Create with an empty list or without the field links nothing.
	assert.Empty(t, e.createProject(e.tokA, map[string]any{"name": "Empty", jEntityIDs: []uuid.UUID{}}).EntityIDs)
	assert.Empty(t, e.createProject(e.tokA, map[string]any{"name": "Omitted"}).EntityIDs)
}

func TestCustomProjectsEntityIDsValidation(t *testing.T) {
	e := newProjectsEnv(t)
	itemA := e.createItem(e.gidA, "A item")
	itemB := e.createItem(e.gidB, "B item")
	before := len(e.listProjects(e.tokA))

	// Unknown and other-group items are 400, and no project is left behind.
	for name, ids := range map[string][]uuid.UUID{
		"unknown item":     {uuid.New()},
		"other group item": {itemB},
		"one bad of two":   {itemA, uuid.New()},
	} {
		rec := e.do(http.MethodPost, pathProjects, e.tokA, map[string]any{"name": "P", jEntityIDs: ids})
		assert.Equal(t, http.StatusBadRequest, rec.Code, "%s: %s", name, rec.Body.String())
	}
	assert.Len(t, e.listProjects(e.tokA), before)

	// A bad item on update is 400 and changes nothing (name or links).
	p := e.createProject(e.tokA, map[string]any{"name": "Keep", jEntityIDs: []uuid.UUID{itemA}})
	rec := e.do(http.MethodPut, fmt.Sprintf("/projects/%s", p.ID), e.tokA,
		map[string]any{"name": "Renamed", jEntityIDs: []uuid.UUID{itemB}})
	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	got := e.getProject(e.tokA, p.ID)
	assert.Equal(t, "Keep", got.Name)
	assert.Equal(t, []uuid.UUID{itemA}, got.EntityIDs)

	// Another group's project is 404 even with valid items of the caller's own group.
	rec = e.do(http.MethodPut, fmt.Sprintf("/projects/%s", p.ID), e.tokB,
		map[string]any{"name": "Hijack", jEntityIDs: []uuid.UUID{itemB}})
	assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	assert.Equal(t, []uuid.UUID{itemA}, e.getProject(e.tokA, p.ID).EntityIDs)

	// A malformed ID is a 400 from the decoder.
	rec = e.do(http.MethodPost, pathProjects, e.tokA, `{"name":"P","entity_ids":["not-a-uuid"]}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	assert.Len(t, e.listProjects(e.tokA), before+1) // only "Keep"
}
