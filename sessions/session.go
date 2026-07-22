package sessions

// Session is an interface that defines an agent session.
type Session interface {
	// ID returns the session ID.
	ID() string
	// Generation returns the current generation number.
	Generation() int
	// NextGeneration returns the next generation number.
	NextGeneration() int
}
