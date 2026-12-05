package gcal_test

import (
	"context"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sysadminsmedia/homebox/backend/internal/custom/gcal"
)

// stallTransport hangs every events request (until the request is cancelled) while on is
// set, like a connection to Google that stops answering.
type stallTransport struct {
	on atomic.Bool
}

func (s *stallTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if s.on.Load() && strings.Contains(req.URL.Path, "/events") {
		<-req.Context().Done()
		return nil, req.Context().Err()
	}
	return http.DefaultTransport.RoundTrip(req)
}

func TestXGcalDefaultHTTPTimeout(t *testing.T) {
	e := newEnv(t)
	e.connect(t)
	opt := e.fake.Options()
	opt.HTTPClient = nil // production: no client configured
	svc := gcal.New(e.ent, testConfig(), opt)

	c, _, err := svc.Client(context.Background(), e.gid)
	require.NoError(t, err)
	assert.Equal(t, gcal.DefaultHTTPTimeout, c.HTTP.Timeout, "the API client keeps the base client's timeout")
}

// A stalled API call times out through the base client's Timeout, which the authorized
// client must inherit (oauth2.NewClient alone drops it).
func TestXGcalAPICallTimesOut(t *testing.T) {
	st := &stallTransport{}
	r := newRecEnv(t, func(o *gcal.Options) {
		o.HTTPClient = &http.Client{Transport: st, Timeout: 100 * time.Millisecond}
	})
	r.lister.set(item("Flush tank", day(2027, 3, 14)))
	st.on.Store(true)

	start := time.Now()
	_, err := r.rec.Reconcile(context.Background(), r.gid)
	require.Error(t, err)
	assert.Less(t, time.Since(start), 5*time.Second)
}

// A stalled run ends at the run deadline and releases the group lock: settings can be
// saved right after, and the failure is recorded on the connection.
func TestXGcalReconcileRunDeadline(t *testing.T) {
	st := &stallTransport{}
	r := newRecEnv(t, func(o *gcal.Options) { o.HTTPClient = &http.Client{Transport: st} })
	rec := gcal.NewReconciler(r.svc, gcal.ReconcilerOptions{RunTimeout: 150 * time.Millisecond},
		gcal.MaintenanceProvider{Source: r.lister, BaseURL: testBaseURL})
	r.lister.set(item("Flush tank", day(2027, 3, 14)))
	st.on.Store(true)

	start := time.Now()
	_, err := rec.Reconcile(context.Background(), r.gid)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 5*time.Second)

	done := make(chan error, 1)
	go func() {
		off := false
		done <- r.svc.UpdateSettings(context.Background(), r.gid, gcal.SettingsInput{IncludeCompleted: &off})
	}()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("UpdateSettings is still blocked on the group lock")
	}

	conn, err := r.svc.Store().GetConnection(context.Background(), r.gid)
	require.NoError(t, err)
	assert.NotEmpty(t, conn.LastError)
}
