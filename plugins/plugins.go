package plugins

import (
	"github.com/zeiss/agents/tools"
)

// Plugin is the interface for a plugin.
type Plugin interface {
	// Name returns the name of the plugin.
	Name() string
	// Init initializes the plugin.
	Init() error
	// Tools returns the tools provided by the plugin.
	Tools() []tools.Tool
}
