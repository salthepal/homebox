package main

// Recurring maintenance wiring for the fork (X8). Kept out of x_register.go so that file only
// gains one call.

import (
	"context"
	"time"

	"github.com/hay-kot/httpkit/graceful"
	"github.com/rs/zerolog/log"

	xapi "github.com/sysadminsmedia/homebox/backend/internal/custom/api"
	xent "github.com/sysadminsmedia/homebox/backend/internal/custom/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/recurring"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/upstream"
)

// recurringDebounce is how long the queue waits for more maintenance changes of a group
// before it brings that group's schedules in step.
const recurringDebounce = 2 * time.Second

// newRecurringService builds the service over the upstream adapters (R10) and registers the
// ent hook that enqueues a group whenever one of its maintenance entries changes.
func newRecurringService(a *app, xc *xent.Client) *recurring.Service {
	svc := recurring.NewService(
		recurring.NewStore(xc),
		upstream.NewMaintenance(a.db, a.repos.MaintEntry),
		upstream.NewEntities(a.db),
		upstream.NewGroups(a.db).ExistingIDs,
	)
	upstream.OnMaintenanceChange(a.db, svc.Enqueue)
	return svc
}

// registerCustomRecurring wires recurring maintenance: the service (stored in deps for the
// routes), the debounced queue and the hourly pass, which also catches item and group
// deletions (they bypass hooks).
func registerCustomRecurring(a *app, xc *xent.Client, runner *graceful.Runner, deps *xapi.Deps) {
	svc := newRecurringService(a, xc)
	deps.Recurring = svc
	runner.AddFunc("x-recurring-queue", func(ctx context.Context) error {
		return svc.Run(ctx, recurringDebounce)
	})
	runner.AddPlugin(NewTask("x-recurring", time.Hour, func(ctx context.Context) {
		if err := svc.EnsureAll(ctx); err != nil {
			log.Error().Err(err).Msg("custom recurring maintenance pass failed")
		}
	}))
}
