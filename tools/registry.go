package tools

import (
	"sync"

	"github.com/zeiss/pkg/slices"
)

// Registry is an interface for registering tools with a function caller.
type Registry interface {
	// Register registers a tool with the given function.
	Register(tools ...Tool)
	// Get returns the function for the given tool.
	Get(name string) (Tool, bool)
	// List returns all registered tools.
	List() []Tool
	// Unregister removes the given tool from the registry.
	Unregister(tool ...Tool)
	// Clear removes all tools from the registry.
	Clear()
}

var _ Registry = (*RegistryImpl)(nil)

// RegistryImpl is an implementation of the Registry interface.
type RegistryImpl struct {
	tools sync.Map
}

// NewRegistry returns a new RegistryImpl instance.
func NewRegistry() *RegistryImpl {
	return &RegistryImpl{}
}

// Register registers a tool with the given function.
func (r *RegistryImpl) Register(tools ...Tool) {
	for _, t := range tools {
		r.tools.Store(t.Name(), t)
	}
}

// Get returns the function for the given tool.
func (r *RegistryImpl) Get(name string) (Tool, bool) {
	tool, ok := r.tools.Load(name)

	if !ok {
		return nil, false
	}

	t, ok := tool.(Tool)
	if !ok {
		return nil, false
	}

	return t, ok
}

// List returns all registered tools.
func (r *RegistryImpl) List() []Tool {
	var tools []Tool

	r.tools.Range(func(_, tool any) bool {
		t, ok := tool.(Tool)
		if !ok {
			return false
		}

		tools = slices.Append(tools, t)

		return true
	})

	return tools
}

// Unregister removes the given tool from the registry.
func (r *RegistryImpl) Unregister(tools ...Tool) {
	for _, t := range tools {
		r.tools.Delete(t.Name())
	}
}

// Clear removes all tools from the registry.
func (r *RegistryImpl) Clear() {
	r.tools.Clear()
}
