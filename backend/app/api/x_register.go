package main

// Fork-only entry point for custom features (.fork/PLAN.md §4). Called once from run() in
// main.go — that call is the only backend seam. Everything custom is wired up here.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-chi/chi/v5"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/hay-kot/httpkit/graceful"
	"github.com/rs/zerolog/log"

	xapi "github.com/sysadminsmedia/homebox/backend/internal/custom/api"
	xconfig "github.com/sysadminsmedia/homebox/backend/internal/custom/config"
	xent "github.com/sysadminsmedia/homebox/backend/internal/custom/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/gcal"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/ics"
	xmigrations "github.com/sysadminsmedia/homebox/backend/internal/custom/migrations"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/projects"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/upstream"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/authroles"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/config"
)

// registerCustom runs custom migrations, opens the custom ent client on upstream's
// *sql.DB, mounts /api/v1/x and registers custom background tasks.
func registerCustom(a *app, cfg *config.Config, router *chi.Mux, chain *errchain.ErrChain, runner *graceful.Runner) error {
	xcfg, err := xconfig.Load()
	if err != nil {
		return fmt.Errorf("custom config: %w", err)
	}

	driver := strings.ToLower(cfg.Database.Driver)
	_, dialect, err := resolveDriver(driver)
	if err != nil {
		return err
	}

	db := a.db.Sql()
	applied, err := xmigrations.Run(context.Background(), db, driver)
	if err != nil {
		return err
	}
	log.Info().Ints64("applied", applied).Msg("custom migrations up to date")

	xc := xent.NewClient(xent.Driver(entsql.OpenDB(dialect, db)))
	gcalOpts := gcalOptions(a)
	deps := xapi.Deps{Ent: xc, Config: xcfg, Gcal: gcalOpts, Projects: newProjectsService(a, xc, db, dialect)}
	registerCustomGcal(a, xcfg, xc, runner, &deps)
	registerCustomRecurring(a, xc, runner, &deps)
	mountCustomRoutes(a, router, chain, deps)

	if missing := xcfg.GcalMissing(); len(missing) > 0 {
		log.Info().Strs("missing", missing).Msg("google calendar sync disabled")
	}

	// Orphan sweeper: upstream deletes bypass custom tables and there are no FKs (D3).
	runner.AddPlugin(NewTask("x-projects-sweep", 24*time.Hour, func(ctx context.Context) {
		if err := deps.Projects.SweepOrphans(ctx); err != nil {
			log.Error().Err(err).Msg("custom projects orphan sweep failed")
		}
	}))
	gsvc := gcal.New(xc, xcfg, gcalOpts)
	runner.AddPlugin(NewTask("x-gcal-sweep", 24*time.Hour, func(ctx context.Context) {
		if n, err := gsvc.SweepOrphans(ctx); err != nil {
			log.Error().Err(err).Msg("custom gcal orphan sweep failed")
		} else if n > 0 {
			log.Info().Int("removed", n).Msg("custom gcal orphan connections removed")
		}
	}))
	runner.AddPlugin(NewTask("x-ics-sweep", 24*time.Hour, func(ctx context.Context) {
		if n, err := ics.NewStore(xc).SweepOrphans(ctx, upstream.NewGroups(a.db).ExistingIDs); err != nil {
			log.Error().Err(err).Msg("custom ics orphan sweep failed")
		} else if n > 0 {
			log.Info().Int("removed", n).Msg("custom ics orphan feed tokens removed")
		}
	}))
	return nil
}

// gcalOptions wires the upstream group adapter into the gcal service (D10).
func gcalOptions(a *app) gcal.Options {
	g := upstream.NewGroups(a.db)
	return gcal.Options{IsMember: g.IsMember, GroupsExist: g.ExistingIDs}
}

// newProjectsService wires the Projects service onto upstream via the adapters (D10).
func newProjectsService(a *app, xc *xent.Client, db *sql.DB, dialect string) *projects.Service {
	svc := projects.NewService(
		projects.NewRepo(xc, db, dialect),
		upstream.NewEntities(a.db),
		upstream.NewMaintenance(a.db, a.repos.MaintEntry),
	)
	svc.SetGroupsExist(upstream.NewGroups(a.db).ExistingIDs) // the sweep removes deleted groups' projects
	return svc
}

// mountCustomRoutes mounts /api/v1/x with upstream's authenticated-user middleware.
func mountCustomRoutes(a *app, router chi.Router, chain *errchain.ErrChain, deps xapi.Deps) {
	userMW := []errchain.Middleware{
		a.mwAuthToken,
		a.mwTenant,
		a.mwRoles(RoleModeOr, authroles.RoleUser.String()),
	}
	router.Route(prefix+"/v1/x", func(r chi.Router) {
		xapi.Mount(r, chain, userMW, deps)
	})
}
