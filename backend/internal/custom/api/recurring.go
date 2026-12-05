package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/hay-kot/httpkit/server"

	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/custom/recurring"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

// RecurringDTO is a recurring maintenance schedule as returned by the API.
type RecurringDTO struct {
	ID                uuid.UUID  `json:"id"`
	EntityID          uuid.UUID  `json:"entity_id"`
	EntityName        string     `json:"entity_name"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	EstCost           *float64   `json:"est_cost"`
	IntervalN         int        `json:"interval_n"`
	IntervalUnit      string     `json:"interval_unit"`
	Anchor            string     `json:"anchor"`
	Summary           string     `json:"summary"`
	NextDate          string     `json:"next_date"`
	CurrentEntryID    *uuid.UUID `json:"current_entry_id"`
	LastCompletedDate *string    `json:"last_completed_date"`
	Active            bool       `json:"active"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// RecurringBody is the create and full-replace update body. active is optional: omitted means
// true on create and unchanged on update.
type RecurringBody struct {
	EntityID     uuid.UUID `json:"entity_id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	EstCost      *float64  `json:"est_cost"`
	IntervalN    int       `json:"interval_n"`
	IntervalUnit string    `json:"interval_unit"`
	Anchor       string    `json:"anchor"`
	NextDate     *string   `json:"next_date"`
	Active       *bool     `json:"active"`
}

func recurringDTO(v recurring.View) RecurringDTO {
	next := v.NextDate
	return RecurringDTO{
		ID:                v.ID,
		EntityID:          v.EntityID,
		EntityName:        v.EntityName,
		Name:              v.Name,
		Description:       v.Description,
		EstCost:           v.EstCost,
		IntervalN:         v.IntervalN,
		IntervalUnit:      v.IntervalUnit,
		Anchor:            v.Anchor,
		Summary:           recurring.Summary(v.IntervalN, v.IntervalUnit),
		NextDate:          *fmtDate(&next),
		CurrentEntryID:    v.CurrentEntryID,
		LastCompletedDate: fmtDate(v.LastCompletedDate),
		Active:            v.Active,
		CreatedAt:         v.CreatedAt,
		UpdatedAt:         v.UpdatedAt,
	}
}

func recurringInput(b RecurringBody) (recurring.Input, error) {
	in := recurring.Input{
		EntityID:     b.EntityID,
		Name:         b.Name,
		Description:  b.Description,
		EstCost:      b.EstCost,
		IntervalN:    b.IntervalN,
		IntervalUnit: strings.TrimSpace(b.IntervalUnit),
		Anchor:       strings.TrimSpace(b.Anchor),
		Active:       b.Active,
	}
	d, err := parseDate("next_date", b.NextDate)
	if err != nil {
		return in, err
	}
	if d != nil {
		in.NextDate = *d
	}
	return in, nil
}

type recurringHandlers struct{ svc *recurring.Service }

// mountRecurring registers the recurring maintenance routes (X8).
func mountRecurring(r chi.Router, chain *errchain.ErrChain, userMW []errchain.Middleware, d Deps) {
	if d.Recurring == nil {
		return
	}
	h := recurringHandlers{svc: d.Recurring}
	route := func(method, path string, fn errchain.HandlerFunc) {
		r.MethodFunc(method, path, chain.ToHandlerFunc(fn, userMW...))
	}
	route(http.MethodGet, "/recurring", h.list)
	route(http.MethodPost, "/recurring", h.create)
	route(http.MethodGet, "/recurring/{id}", h.get)
	route(http.MethodPut, "/recurring/{id}", h.update)
	route(http.MethodDelete, "/recurring/{id}", h.delete)
	route(http.MethodPost, "/recurring/{id}/skip", h.skip)
}

func (h recurringHandlers) list(w http.ResponseWriter, r *http.Request) error {
	gid := services.NewContext(r.Context()).GID
	var entityID *uuid.UUID
	if s := r.URL.Query().Get("entity_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			return validate.NewRequestError(errors.New("entity_id must be a UUID"), http.StatusBadRequest)
		}
		entityID = &id
	}
	vs, err := h.svc.List(r.Context(), gid, entityID)
	if err != nil {
		return mapErr(err)
	}
	out := make([]RecurringDTO, len(vs))
	for i, v := range vs {
		out[i] = recurringDTO(v)
	}
	return server.JSON(w, http.StatusOK, out)
}

func (h recurringHandlers) create(w http.ResponseWriter, r *http.Request) error {
	gid := services.NewContext(r.Context()).GID
	body, err := decode[RecurringBody](r, false)
	if err != nil {
		return err
	}
	in, err := recurringInput(body)
	if err != nil {
		return mapErr(err)
	}
	v, err := h.svc.Create(r.Context(), gid, in)
	if err != nil {
		return mapErr(err)
	}
	return server.JSON(w, http.StatusCreated, recurringDTO(v))
}

func (h recurringHandlers) get(w http.ResponseWriter, r *http.Request) error {
	gid := services.NewContext(r.Context()).GID
	id, err := routeID(r, "id")
	if err != nil {
		return err
	}
	v, err := h.svc.Get(r.Context(), gid, id)
	if err != nil {
		return mapErr(err)
	}
	return server.JSON(w, http.StatusOK, recurringDTO(v))
}

func (h recurringHandlers) update(w http.ResponseWriter, r *http.Request) error {
	gid := services.NewContext(r.Context()).GID
	id, err := routeID(r, "id")
	if err != nil {
		return err
	}
	body, err := decode[RecurringBody](r, false)
	if err != nil {
		return err
	}
	in, err := recurringInput(body)
	if err != nil {
		return mapErr(err)
	}
	v, err := h.svc.Update(r.Context(), gid, id, in)
	if err != nil {
		return mapErr(err)
	}
	return server.JSON(w, http.StatusOK, recurringDTO(v))
}

// delete removes a schedule; ?keep_entry=true keeps its open maintenance entry.
func (h recurringHandlers) delete(w http.ResponseWriter, r *http.Request) error {
	gid := services.NewContext(r.Context()).GID
	id, err := routeID(r, "id")
	if err != nil {
		return err
	}
	keep := false
	switch r.URL.Query().Get("keep_entry") {
	case "", "false", "0":
	case "true", "1":
		keep = true
	default:
		return validate.NewRequestError(errors.New("keep_entry must be true or false"), http.StatusBadRequest)
	}
	if err := h.svc.Delete(r.Context(), gid, id, keep); err != nil {
		return mapErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h recurringHandlers) skip(w http.ResponseWriter, r *http.Request) error {
	gid := services.NewContext(r.Context()).GID
	id, err := routeID(r, "id")
	if err != nil {
		return err
	}
	v, err := h.svc.Skip(r.Context(), gid, id)
	if err != nil {
		return mapErr(err)
	}
	return server.JSON(w, http.StatusOK, recurringDTO(v))
}
