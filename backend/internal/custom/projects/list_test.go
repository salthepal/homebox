package projects_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sysadminsmedia/homebox/backend/internal/custom/projects"
)

// Item names reused across the list tests.
const (
	bathroomFan   = "Bathroom fan"
	deckStain     = "Deck stain"
	insulateAttic = "Insulate attic"
	upgradeNAS    = "upgrade NAS"
)

// X7: search, status and item filters, and sort orders, identical on SQLite and Postgres.
func TestXProjectsListFilterAndSort(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	gid, other := uuid.New(), uuid.New()
	d := func(m int) *time.Time { t := time.Date(2027, time.Month(m), 1, 0, 0, 0, 0, time.UTC); return &t }

	mk := func(g uuid.UUID, name, desc, status string, prio int, target *time.Time) projects.Project {
		t.Helper()
		p, err := r.CreateProject(ctx, g, projects.ProjectInput{
			Name: name, Description: desc, Status: status, Priority: prio, TargetDate: target,
		})
		require.NoError(t, err)
		time.Sleep(5 * time.Millisecond) // distinct created_at
		return p
	}
	attic := mk(gid, insulateAttic, "Blown-in CELLULOSE", projects.StatusPlanning, 1, d(6))
	nas := mk(gid, upgradeNAS, "10GbE", projects.StatusInProgress, 3, nil)
	deck := mk(gid, deckStain, "", projects.StatusDone, 0, d(3))
	mk(gid, bathroomFan, "vent to the attic", projects.StatusIdea, 2, d(9))
	mk(other, "Attic in another group", "", projects.StatusIdea, 3, nil)

	item := uuid.New()
	require.NoError(t, r.ReplaceEntities(ctx, gid, nas.ID, []uuid.UUID{item}))
	require.NoError(t, r.ReplaceEntities(ctx, gid, deck.ID, []uuid.UUID{item, uuid.New()}))

	names := func(f projects.ListFilter) []string {
		t.Helper()
		ps, err := r.ListProjects(ctx, gid, f)
		require.NoError(t, err)
		out := make([]string, len(ps))
		for i, p := range ps {
			out[i] = p.Name
		}
		return out
	}

	assert.Equal(t, []string{bathroomFan, deckStain, upgradeNAS, insulateAttic}, names(projects.ListFilter{}), "newest first")
	assert.Equal(t, []string{bathroomFan, insulateAttic}, names(projects.ListFilter{Q: "ATTIC"}), "name or description, any case, own group only")
	assert.Equal(t, []string{insulateAttic}, names(projects.ListFilter{Q: "cellulose"}))
	assert.Empty(t, names(projects.ListFilter{Q: "attic%"}), "% is literal")
	assert.Empty(t, names(projects.ListFilter{Q: "N_S"}), "_ is literal")
	assert.Equal(t, []string{upgradeNAS, insulateAttic},
		names(projects.ListFilter{Statuses: []string{projects.StatusPlanning, projects.StatusInProgress}}))
	assert.Equal(t, []string{deckStain, upgradeNAS}, names(projects.ListFilter{EntityID: &item}))
	none := uuid.New()
	assert.Empty(t, names(projects.ListFilter{EntityID: &none}))
	assert.Equal(t, []string{upgradeNAS}, names(projects.ListFilter{EntityID: &item, Statuses: []string{projects.StatusInProgress}}))

	assert.Equal(t, []string{bathroomFan, deckStain, insulateAttic, upgradeNAS}, names(projects.ListFilter{Sort: projects.SortName}), "case-insensitive")
	assert.Equal(t, []string{upgradeNAS, bathroomFan, insulateAttic, deckStain}, names(projects.ListFilter{Sort: projects.SortPriority}))
	assert.Equal(t, []string{deckStain, insulateAttic, bathroomFan, upgradeNAS}, names(projects.ListFilter{Sort: projects.SortTargetDate}), "no target date last")

	_, err := r.UpdateProject(ctx, gid, attic.ID, projects.ProjectInput{Name: attic.Name, Priority: 1})
	require.NoError(t, err)
	assert.Equal(t, insulateAttic, names(projects.ListFilter{Sort: projects.SortUpdated})[0])

	for _, f := range []projects.ListFilter{
		{Statuses: []string{"nope"}},
		{Sort: "random"},
		{Q: string(make([]byte, 256))},
	} {
		_, err := r.ListProjects(ctx, gid, f)
		assert.ErrorIs(t, err, projects.ErrInvalid, "%+v", f)
	}
}
