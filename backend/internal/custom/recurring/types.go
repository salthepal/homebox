// Package recurring implements recurring maintenance (X8): a schedule ("every 3 months,
// counted from completion") keeps exactly one open upstream scheduled maintenance entry on
// an item, and creates the next one when that entry is completed. Google Calendar sync and
// the ICS feed pick the entries up like any other maintenance.
package recurring

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrNotFound: no such schedule in the caller's group.
	ErrNotFound = errors.New("recurring: not found")
	// ErrInvalid: input that fails validation.
	ErrInvalid = errors.New("recurring: invalid input")
)

// Units and anchors.
const (
	UnitDay   = "day"
	UnitWeek  = "week"
	UnitMonth = "month"
	UnitYear  = "year"

	// AnchorCompletion counts the next due date from the day the work was done.
	AnchorCompletion = "completion"
	// AnchorFixed keeps a fixed series (the 1st of every month), whenever the work is done.
	AnchorFixed = "fixed"
)

// Limits.
const (
	maxName        = 255
	maxDescription = 2000 // upstream entries allow 2500; the "Recurring: …" line needs room
	maxInterval    = 999
)

// Schedule is one recurring maintenance schedule.
type Schedule struct {
	ID                uuid.UUID
	GroupID           uuid.UUID
	EntityID          uuid.UUID
	Name              string
	Description       string
	EstCost           *float64
	IntervalN         int
	IntervalUnit      string
	Anchor            string
	AnchorDate        time.Time
	NextDate          time.Time
	CurrentEntryID    *uuid.UUID
	LastCompletedDate *time.Time
	Active            bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Input is the editable part of a schedule (create and full-replace update).
type Input struct {
	EntityID     uuid.UUID
	Name         string
	Description  string
	EstCost      *float64
	IntervalN    int
	IntervalUnit string
	Anchor       string // "" = completion
	NextDate     time.Time
	Active       *bool // nil = true on create, unchanged on update
}

// View is a schedule with its item's name ("" when the item is gone).
type View struct {
	Schedule
	EntityName string
}
