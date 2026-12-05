package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/usergroup"
)

// Helpers shared by the fork's app-level tests (x_*_test.go).

// decodeBody unmarshals a JSON response body into T.
func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &v), rec.Body.String())
	return v
}

// setGroupRole makes every member of gid an owner (true) or an ordinary user (false).
func setGroupRole(t *testing.T, a *app, gid uuid.UUID, owner bool) {
	t.Helper()
	role := usergroup.RoleUser
	if owner {
		role = usergroup.RoleOwner
	}
	n, err := a.db.UserGroup.Update().Where(usergroup.GroupID(gid)).SetRole(role).Save(context.Background())
	require.NoError(t, err)
	require.Positive(t, n)
}
