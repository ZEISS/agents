package sessions

import (
	"errors"
	"time"
)

// SchemaVersion is the schema version of the snapshot.
const SchemaVersion = "2026-09-06"

var (
	// ErrNoSnapshot is returned when no snapshot is found.
	ErrNoSnapshot = errors.New("sessions: no snapshot")
	// ErrUnimplemented is returned when an unimplemented method is called.
	ErrUnimplemented = errors.New("sessions: unimplemented")
)

// Scope represents the scope of the session.
type Scope int

const (
	// SingleAgent represents a single-agent scope.
	SingleAgent Scope = iota
	// MultiAgent represents a multi-agent scope.
	MultiAgent
)

// Snapshot represents a snapshot of the session state.
type Snapshot interface {
	// Scope returns the scope of the snapshot.
	Scope() Scope
	// SchemaVersion returns the schema version of the snapshot.
	SchemaVersion() string
	// CreatedAt returns the time the snapshot was created.
	CreatedAt() time.Time
	// Data that is from the framework.
	Data() map[string]any
	// AppData that is the application owned-data.
	AppData() map[string]any
}
