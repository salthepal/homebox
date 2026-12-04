package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	xconfig "github.com/sysadminsmedia/homebox/backend/internal/custom/config"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/gcal/gcaltest"
	"github.com/sysadminsmedia/homebox/backend/internal/web/mid"
)

// X4: managing Google Calendar is owner-only, like the ICS feed. Members still see the status
// (with can_manage=false) and can press "Sync now".
func TestCustomGcalManageIsOwnerOnly(t *testing.T) {
	a, token, gid, deps := newCustomTestApp(t)
	fake := gcaltest.New(t)
	deps.Config = xconfig.Config{
		PublicBaseURL: gcalTestBaseURL, GoogleClientID: "id", GoogleClientSecret: gcalTestSecret,
		SecretKey: bytes.Repeat([]byte{3}, 32), GcalSyncInterval: 15 * time.Minute,
	}
	deps.Gcal = realGcalOptions(a, fake)
	r := chi.NewRouter()
	mountCustomRoutes(a, r, errchain.New(mid.Errors(zerolog.Nop())), deps)
	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	st := decodeBody[struct {
		CanManage bool `json:"can_manage"`
	}](t, do(http.MethodGet, "/api/v1/x/gcal/status", ""))
	assert.True(t, st.CanManage, "owner can manage")

	setGroupRole(t, a, gid, false)
	st = decodeBody[struct {
		CanManage bool `json:"can_manage"`
	}](t, do(http.MethodGet, "/api/v1/x/gcal/status", ""))
	assert.False(t, st.CanManage)
	for _, c := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/v1/x/gcal/connect", ""},
		{http.MethodGet, "/api/v1/x/gcal/calendars", ""},
		{http.MethodPut, "/api/v1/x/gcal/settings", `{"reminder_minutes":60}`},
		{http.MethodPost, "/api/v1/x/gcal/disconnect", ""},
	} {
		rec := do(c.method, c.path, c.body)
		assert.Equal(t, http.StatusForbidden, rec.Code, "%s %s: %s", c.method, c.path, rec.Body.String())
	}
	// Sync now stays open to members (here: nothing wired to sync, so 409, not 403).
	assert.NotEqual(t, http.StatusForbidden, do(http.MethodPost, "/api/v1/x/gcal/sync", "").Code)
}

// X4: gcal bodies are decoded strictly, like the projects routes.
func TestCustomGcalStrictBodies(t *testing.T) {
	g := newGcalAPI(t, true)
	rec := g.do(http.MethodPut, "/api/v1/x/gcal/settings", map[string]any{"reminder_minutez": 5}, true)
	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	rec = g.do(http.MethodPost, "/api/v1/x/gcal/disconnect", map[string]any{"remove_events": "yes"}, true)
	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
}

// X4: ping uses snake_case like every other custom response.
func TestCustomPingSnakeCase(t *testing.T) {
	a, token, gid, deps := newCustomTestApp(t)
	r := chi.NewRouter()
	mountCustomRoutes(a, r, errchain.New(mid.Errors(zerolog.Nop())), deps)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/x/ping", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := decodeBody[map[string]any](t, rec)
	assert.Equal(t, gid.String(), body["group_id"])
	assert.NotContains(t, body, "groupId")
}
