package sessions

import "github.com/google/uuid"

const (
	DefaultGeneration = 0
)

// Session is an interface that defines an agent session.
type Session interface {
	// ID returns the session ID.
	ID() string
	// Generation returns the current generation number.
	Generation() int
	// NextGeneration returns the next generation number.
	NextGeneration() int
}

var _ Session = (*SessionImpl)(nil)

// SessionImpl is the implementation of the Session interface.
type SessionImpl struct {
	id         uuid.UUID
	generation int
}

// NewSession creates a new SessionImpl.
func NewSession() *SessionImpl {
	id := uuid.New()
	return &SessionImpl{
		id:         id,
		generation: DefaultGeneration,
	}
}

// ID returns the session ID.
func (s *SessionImpl) ID() string {
	return s.id.String()
}

// Generation returns the current generation number.
func (s *SessionImpl) Generation() int {
	return s.generation
}

// NextGeneration returns the next generation number.
func (s *SessionImpl) NextGeneration() int {
	s.generation++
	return s.generation
}
