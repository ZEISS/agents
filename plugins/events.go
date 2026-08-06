package plugins

import "github.com/katallaxie/pkg/utilx"

type isPluginEvent interface {
	isPluginEvent()
}

// NewPluginEvent returns a new PluginEvent.
func NewPluginEvent(event isPluginEvent) *PluginEvent {
	return &PluginEvent{Event: event}
}

// PluginEvent is a struct that holds a plugin event.
type PluginEvent struct {
	Event isPluginEvent
}

func (e PluginEvent) IsPluginEvent() {}

// GetEvent returns the plugin event.
func (e *PluginEvent) GetEvent() isPluginEvent {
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
