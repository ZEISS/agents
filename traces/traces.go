package traces

// Tracer is an interface for tracing chat events.
type Tracer interface {
	Trace(event Event)
}

// Event is an interface for chat events to be traced.
type Event interface {
	isTraceEvent()
}

// NoopTracer is a no-op tracer that discards all events.
type NoopTracer struct{}

// Trace discards the event.
func (NoopTracer) Trace(_ Event) {}

// Noop is a ready-to-use NoopTracer.
var Noop Tracer = NoopTracer{}
