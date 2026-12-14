package plugins

import "github.com/zeiss/pkg/utilx"

// IsPluginEvent is an interface that marks a plugin event.
type IsPluginEvent interface {
	isPluginEvent()
}

// NewPluginEvent returns a new PluginEvent.
func NewPluginEvent(event IsPluginEvent) *PluginEvent {
	return &PluginEvent{Event: event}
}

// PluginEvent is a struct that holds a plugin event.
type PluginEvent struct {
	Event IsPluginEvent
}

// IsPluginEvent is a marker method to indicate that the event is a plugin event.
func (e *PluginEvent) IsPluginEvent() {}

// GetEvent returns the plugin event.
func (e *PluginEvent) GetEvent() IsPluginEvent {
	if utilx.NotNil(e) {
		return e.Event
	}

	return nil
}

// GetInitEvent returns an InitPluginEvent.
func (e *PluginEvent) GetInitEvent() *InitPluginEvent {
	if e, ok := e.GetEvent().(*InitPluginEvent); ok {
		return e
	}

	return nil
}

// InitPluginEvent is a struct that holds an initiate plugin event.
type InitPluginEvent struct{}

func (e InitPluginEvent) isPluginEvent() {}
