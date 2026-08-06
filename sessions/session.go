package sessions

import (
	"github.com/google/uuid"
)

const (
	// DefaultName is the default name of the session.
	DefaultName = "agents:plugins:session"
)

// SnapshotTriggerCallback is a function that determines when a snapshot should be taken.
type SnapshotTriggerCallback func(session Session) bool

// Session is an interface that defines an agent session.
type Session interface {
	// ID returns the session ID.
	ID() string
	// Restore restores the session from a snapshot.
	Restore(snapshot Snapshot) error
	// Snapshot return the current snapshot
	Snapshot() (Snapshot, error)
}

var _ Session = (*SessionImpl)(nil)

// SessionImpl is the implementation of the Session interface.
type SessionImpl struct {
	opts *Opts
}

// Opts is a struct that holds the options for creating a session.
type Opts struct {
	// ID is the session ID.
	ID uuid.UUID `json:"id"`
}

// Opt is a function to update the options.
type Opt func(*Opts)

// WithID returns an Opt that sets the session ID.
func WithID(id uuid.UUID) Opt {
	return func(opts *Opts) {
		opts.ID = id
	}
}

// NewSession creates a new SessionImpl.
func NewSession(opts ...Opt) *SessionImpl {
	options := new(Opts)
	options.ID = uuid.New()

	for _, opt := range opts {
		opt(options)
	}

	s := new(SessionImpl)
	s.opts = options

	return s
}

// ID returns the session ID.
func (s *SessionImpl) ID() string {
	return s.opts.ID.String()
}

// Restore restores the session from a snapshot.
func (s *SessionImpl) Restore(snapshot Snapshot) error {
	return ErrUnimplemented
}

// Snapshot returns the current snapshot.
func (s *SessionImpl) Snapshot() (Snapshot, error) {
	return nil, ErrUnimplemented
}
