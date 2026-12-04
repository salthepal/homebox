package projects_test

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sysadminsmedia/homebox/backend/internal/custom/projects"
)

// X3: reopening a done step detaches its maintenance entry, so completing it again logs a
// new one instead of silently overwriting the reference.
func TestXProjectsReopenClearsMaintenanceRef(t *testing.T) {
	ctx := context.Background()
	s, _, f := newSvc(t)
	gid := uuid.New()
	p, st := loggedStep(t, s, gid)

	done, err := s.CompleteStep(ctx, gid, p.ID, st.ID, projects.CompleteInput{})
	require.NoError(t, err)
	first := *done.MaintenanceEntryID

	reopened, err := s.UpdateStep(ctx, gid, p.ID, st.ID, projects.StepInput{
		Title: st.Title, Status: projects.StepTodo, EntityID: st.EntityID, LogAsMaintenance: true,
	})
	require.NoError(t, err)
	assert.Nil(t, reopened.MaintenanceEntryID)
	assert.Nil(t, reopened.CompletedAt)

	again, err := s.CompleteStep(ctx, gid, p.ID, st.ID, projects.CompleteInput{})
	require.NoError(t, err)
	require.NotNil(t, again.MaintenanceEntryID)
	assert.NotEqual(t, first, *again.MaintenanceEntryID)
	assert.EqualValues(t, 2, atomic.LoadInt32(&f.created))
}

// X3: the maintenance entry is dated with the client's day when one is given.
func TestXProjectsCompleteStepDate(t *testing.T) {
	ctx := context.Background()
	s, _, f := newSvc(t)
	gid := uuid.New()
	p, st := loggedStep(t, s, gid)

	future := time.Now().AddDate(0, 0, 5)
	_, err := s.CompleteStep(ctx, gid, p.ID, st.ID, projects.CompleteInput{Date: &future})
	require.ErrorIs(t, err, projects.ErrInvalid)

	day := time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)
	_, err = s.CompleteStep(ctx, gid, p.ID, st.ID, projects.CompleteInput{Date: &day})
	require.NoError(t, err)
	f.mu.Lock()
	defer f.mu.Unlock()
	assert.True(t, f.last.Date.Equal(day), "entry dated %v, want %v", f.last.Date, day)
}

func TestXProjectsValidateURLAndLongText(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newSvc(t)
	gid := uuid.New()
	p, err := s.Create(ctx, gid, projects.ProjectInput{Name: "P"})
	require.NoError(t, err)

	for _, bad := range []string{"javascript:alert(1)", "ftp://x.example", "/relative", "https://"} {
		u := bad
		_, err := s.AddStep(ctx, gid, p.ID, projects.StepInput{Title: "S", URL: &u})
		require.ErrorIs(t, err, projects.ErrInvalid, bad)
	}
	u := "https://example.com/part?id=1"
	_, err = s.AddStep(ctx, gid, p.ID, projects.StepInput{Title: "S", URL: &u})
	require.NoError(t, err)

	long := strings.Repeat("x", 64<<10+1)
	_, err = s.AddStep(ctx, gid, p.ID, projects.StepInput{Title: "S", Notes: long})
	require.ErrorIs(t, err, projects.ErrInvalid)
	_, err = s.Create(ctx, gid, projects.ProjectInput{Name: "Q", Description: long})
	require.ErrorIs(t, err, projects.ErrInvalid)
}

// X3: concurrent AddStep calls on one project never share a position.
func TestXProjectsAddStepPositionsUnique(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	gid := uuid.New()
	p, err := r.CreateProject(ctx, gid, projects.ProjectInput{Name: "P"})
	require.NoError(t, err)

	const n = 8
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = r.AddStep(ctx, gid, p.ID, projects.StepInput{Title: "S"}) // SQLite may report busy; that's fine
		}()
	}
	wg.Wait()
	got, err := r.GetProject(ctx, gid, p.ID)
	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	seen := map[int]bool{}
	for _, st := range got.Steps {
		assert.False(t, seen[st.Position], "duplicate position %d", st.Position)
		seen[st.Position] = true
	}
}

// X3: deleting a project removes its links in the same transaction; another group's project
// is not found and nothing is deleted.
func TestXProjectsDeleteRemovesLinks(t *testing.T) {
	ctx := context.Background()
	r, d := newRepo(t)
	gid := uuid.New()
	p, err := r.CreateProject(ctx, gid, projects.ProjectInput{Name: "P"})
	require.NoError(t, err)
	require.NoError(t, r.ReplaceEntities(ctx, gid, p.ID, []uuid.UUID{uuid.New(), uuid.New()}))
	_, err = r.AddStep(ctx, gid, p.ID, projects.StepInput{Title: "S"})
	require.NoError(t, err)

	require.ErrorIs(t, r.DeleteProject(ctx, uuid.New(), p.ID), projects.ErrNotFound)
	assert.Equal(t, 2, count(t, d, "x_project_entities"))

	require.NoError(t, r.DeleteProject(ctx, gid, p.ID))
	assert.Equal(t, 0, count(t, d, "x_project_entities"))
	assert.Equal(t, 0, count(t, d, "x_project_steps"))
	assert.Equal(t, 0, count(t, d, "x_projects"))
	require.ErrorIs(t, r.DeleteProject(ctx, gid, p.ID), projects.ErrNotFound)
}

// X3: the sweep removes the projects of groups that no longer exist, and only those.
func TestXProjectsSweepDeletedGroups(t *testing.T) {
	ctx := context.Background()
	s, r, _ := newSvc(t)
	alive, gone := uuid.New(), uuid.New()
	for _, gid := range []uuid.UUID{alive, gone} {
		p, err := s.Create(ctx, gid, projects.ProjectInput{Name: "P"})
		require.NoError(t, err)
		_, err = s.AddStep(ctx, gid, p.ID, projects.StepInput{Title: "S"})
		require.NoError(t, err)
		require.NoError(t, r.ReplaceEntities(ctx, gid, p.ID, []uuid.UUID{uuid.New()}))
	}
	s.SetGroupsExist(func(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]struct{}, error) {
		assert.ElementsMatch(t, []uuid.UUID{alive, gone}, ids)
		return map[uuid.UUID]struct{}{alive: {}}, nil
	})
	require.NoError(t, s.SweepOrphans(ctx))

	left, err := r.ListProjects(ctx, alive, projects.ListFilter{})
	require.NoError(t, err)
	assert.Len(t, left, 1)
	none, err := r.ListProjects(ctx, gone, projects.ListFilter{})
	require.NoError(t, err)
	assert.Empty(t, none)
}
