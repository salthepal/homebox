package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/gcal"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/projects"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/recurring"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

// Shared HTTP plumbing for every custom feature: one strict body decoder, one error mapping
// and one ownership check, so projects, Google Calendar and the ICS feed answer alike.

const maxBody = 1 << 20

// ErrForbidden is returned (or wrapped) by handlers when the caller may not do something.
var ErrForbidden = errors.New("forbidden")

// Groups answers group questions for the handlers (upstream.Groups implements it).
type Groups interface {
	// IsOwner reports whether the user owns the group.
	IsOwner(ctx context.Context, gid, uid uuid.UUID) (bool, error)
	// GroupExists reports whether the group still exists.
	GroupExists(ctx context.Context, gid uuid.UUID) (bool, error)
}

// decode reads exactly one JSON value of type T (at most 1 MiB, unknown fields rejected).
// With allowEmpty an empty body yields the zero value.
func decode[T any](r *http.Request, allowEmpty bool) (T, error) {
	var v T
	body := http.MaxBytesReader(nil, r.Body, maxBody)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		if errors.Is(err, io.EOF) && allowEmpty {
			return v, nil
		}
		return v, validate.NewRequestError(fmt.Errorf("invalid request body: %w", err), http.StatusBadRequest)
	}
	// Exactly one JSON value: anything after it (another value, garbage) is a 400.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return v, validate.NewRequestError(errors.New("invalid request body: unexpected data after JSON value"), http.StatusBadRequest)
	}
	return v, nil
}

// mapErr turns service errors of any custom feature into HTTP errors. Rows of other groups
// are reported as 404, exactly like missing ones. Unknown errors pass through (500).
func mapErr(err error) error {
	var nc *gcal.NotConfiguredError
	var ae *gcal.APIError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrForbidden):
		return validate.NewRequestError(err, http.StatusForbidden)
	case errors.Is(err, projects.ErrNotFound), errors.Is(err, recurring.ErrNotFound):
		return validate.NewRequestError(errors.New("not found"), http.StatusNotFound)
	case errors.Is(err, projects.ErrInvalid), errors.Is(err, recurring.ErrInvalid), errors.Is(err, gcal.ErrInvalidSetting):
		return validate.NewRequestError(err, http.StatusBadRequest)
	case errors.Is(err, projects.ErrConflict):
		return validate.NewRequestError(err, http.StatusConflict)
	case errors.As(err, &nc):
		return validate.NewRequestError(err, http.StatusConflict)
	case errors.Is(err, gcal.ErrNotConnected):
		return validate.NewRequestError(errors.New("google calendar is not connected"), http.StatusNotFound)
	case errors.Is(err, gcal.ErrBroken):
		return validate.NewRequestError(errors.New("google connection is broken, reconnect Google Calendar"), http.StatusConflict)
	case errors.Is(err, gcal.ErrCalendarNotSet):
		return validate.NewRequestError(errors.New("choose a calendar first"), http.StatusConflict)
	case errors.As(err, &ae):
		return validate.NewRequestError(errors.New("google calendar request failed"), http.StatusBadGateway)
	}
	return err
}

// requireOwner allows only owners of the caller's group (403 otherwise). It fails closed:
// with no group adapter wired, nobody passes.
func requireOwner(r *http.Request, g Groups, what string) error {
	ok, err := isOwner(r, g)
	if err != nil {
		return err
	}
	if !ok {
		return mapErr(fmt.Errorf("%w: only the group owner can %s", ErrForbidden, what))
	}
	return nil
}

func isOwner(r *http.Request, g Groups) (bool, error) {
	if g == nil {
		return false, nil
	}
	auth := services.NewContext(r.Context())
	return g.IsOwner(r.Context(), auth.GID, auth.UID)
}
