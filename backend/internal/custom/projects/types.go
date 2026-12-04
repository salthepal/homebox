// Package projects is the repository (and later service) for the Projects feature: ordered
// multi-step upgrades linked to upstream items (.fork/PLAN.md §6).
//
// Every repository method takes the caller's group ID and filters by it, so one group can
// never read or modify another group's data. Upstream IDs (group, entity, maintenance entry)
// are plain UUIDs; this package never touches upstream tables (R4).
package projects

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned when a row doesn't exist or belongs to another group.
var ErrNotFound = errors.New("projects: not found")

// ErrInvalid is returned for input that fails validation (bad status, empty title, ...).
var ErrInvalid = errors.New("projects: invalid input")

// Project statuses.
const (
	StatusIdea       = "idea"
	StatusPlanning   = "planning"
	StatusInProgress = "in_progress"
	StatusOnHold     = "on_hold"
	StatusDone       = "done"
	StatusCancelled  = "cancelled"
)

// Step statuses.
const (
	StepTodo    = "todo"
	StepDoing   = "doing"
	StepBlocked = "blocked"
	StepDone    = "done"
	StepSkipped = "skipped"
)

// Project is a project with its steps and linked item IDs loaded.
type Project struct {
	ID          uuid.UUID
	GroupID     uuid.UUID
	Name        string
	Description string
	Status      string
	Priority    int
	TargetDate  *time.Time
	Budget      *float64
	StartedAt   *time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Steps       []Step
	EntityIDs   []uuid.UUID
}

// Step is one ordered step of a project.
type Step struct {
	ID                 uuid.UUID
	ProjectID          uuid.UUID
	Position           int
	Title              string
	Notes              string
	Status             string
	DueDate            *time.Time
	EstCost            *float64
	ActualCost         *float64
	URL                *string
	EntityID           *uuid.UUID
	LogAsMaintenance   bool
	MaintenanceEntryID *uuid.UUID
	CompletedAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// ProjectInput is the editable part of a project (create and full-replace update).
// Empty Status means "idea" on create and "keep current" on update.
//
// EntityIDs is optional and handled by the Service (the Repo ignores it): nil means "no
// links" on create and "keep current links" on update; non-nil replaces the links with
// exactly that set (an empty slice clears them).
type ProjectInput struct {
	Name        string
	Description string
	Status      string
	Priority    int
	TargetDate  *time.Time
	Budget      *float64
	EntityIDs   *[]uuid.UUID
}

// StepInput is the editable part of a step (create and full-replace update).
// Empty Status means "todo" on create and "keep current" on update.
// Changing Status to done sets CompletedAt, and leaving done clears it.
type StepInput struct {
	Title            string
	Notes            string
	Status           string
	DueDate          *time.Time
	EstCost          *float64
	ActualCost       *float64
	URL              *string
	EntityID         *uuid.UUID
	LogAsMaintenance bool
}

// ListFilter narrows and orders ListProjects. The zero value lists every project, newest first.
type ListFilter struct {
	// Statuses keeps projects in any of these statuses; empty means all.
	Statuses []string
	// Q keeps projects whose name or description contains it, ignoring case.
	Q string
	// EntityID keeps projects linked to this item.
	EntityID *uuid.UUID
	// Sort is one of the Sort* values; "" means SortCreated.
	Sort string
}

// List orders (ListFilter.Sort). Ties fall back to newest first, then ID, so pages are stable.
const (
	SortCreated    = "created"     // newest first
	SortUpdated    = "updated"     // most recently changed first
	SortName       = "name"        // A–Z, ignoring case
	SortPriority   = "priority"    // urgent first
	SortTargetDate = "target_date" // soonest first, projects without one last
)

// maxQuery caps the search text.
const maxQuery = 255

// StepCompletion is applied by CompleteStep.
type StepCompletion struct {
	ActualCost         *float64
	LogAsMaintenance   bool
	MaintenanceEntryID *uuid.UUID
	At                 time.Time
}

func validProjectStatus(s string) bool {
	switch s {
	case StatusIdea, StatusPlanning, StatusInProgress, StatusOnHold, StatusDone, StatusCancelled:
		return true
	}
	return false
}

func validStepStatus(s string) bool {
	switch s {
	case StepTodo, StepDoing, StepBlocked, StepDone, StepSkipped:
		return true
	}
	return false
}
