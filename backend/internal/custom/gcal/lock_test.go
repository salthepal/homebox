package gcal_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sysadminsmedia/homebox/backend/internal/custom/gcal"
)

// blockingProvider holds a reconcile run inside Desired until release is closed.
type blockingProvider struct {
	entered chan struct{}
	release chan struct{}
	inner   gcal.SourceProvider
}

func (b blockingProvider) SourceType() string { return b.inner.SourceType() }

func (b blockingProvider) Desired(ctx context.Context, gid uuid.UUID, conn gcal.Connection) ([]gcal.Desired, error) {
	close(b.entered)
	<-b.release
	return b.inner.Desired(ctx, gid, conn)
}

// X3: Disconnect waits for a running sync of the same group, so the sync can't re-create
// links after the connection is gone.
func TestXGcalDisconnectWaitsForRunningSync(t *testing.T) {
	r := newRecEnv(t, nil)
	r.lister.set(item("Flush tank", day(2027, 3, 14)))
	bp := blockingProvider{entered: make(chan struct{}), release: make(chan struct{}),
		inner: gcal.MaintenanceProvider{Source: r.lister, BaseURL: testBaseURL}}
	rec := gcal.NewReconciler(r.svc, gcal.ReconcilerOptions{}, bp)

	syncDone := make(chan error, 1)
	go func() { _, err := rec.Reconcile(context.Background(), r.gid); syncDone <- err }()
	<-bp.entered

	discDone := make(chan error, 1)
	go func() { _, err := r.svc.Disconnect(context.Background(), r.gid, false); discDone <- err }()
	select {
	case err := <-discDone:
		t.Fatalf("Disconnect finished while a sync of the group was running (err: %v)", err)
	case <-time.After(150 * time.Millisecond):
	}

	close(bp.release)
	require.NoError(t, <-syncDone)
	require.NoError(t, <-discDone)
	links, err := r.svc.Store().ListLinks(context.Background(), r.gid)
	require.NoError(t, err)
	assert.Empty(t, links, "no links survive the disconnect")
}
