package tools

import (
	"context"
	"errors"

	"github.com/zeiss/pkg/utilx"
	"github.com/zeiss/prompts"
)

var (
	// ErrNotFunctionTool is returned when a tool is not a function tool.
	ErrNotFunctionTool = errors.New("agents: the tool is not a function tool")
)

// FunctionToolCallback is a function that can be called with a context and arguments.
type FunctionToolCallback func(ctx context.Context, args ...any) (any, error)

// Registry is an interface for registering tools with a function caller.
type Registry interface {
	// Register registers a tool with the given function.
	Register(tool prompts.Tool, callback FunctionToolCallback) error
	// Get returns the function for the given tool.
	Get(name string) (FunctionToolCallback, bool)
	// Unregister removes the given tool from the registry.
	Unregister(tool prompts.Tool) error
}

var _ Registry = (*RegistryImpl)(nil)

// RegistryImpl is an implementation of the Registry interface.
type RegistryImpl struct {
	tools map[string]FunctionToolCallback
}

// NewRegistry returns a new RegistryImpl instance.
func NewRegistry() Registry {
	return &RegistryImpl{
		tools: make(map[string]FunctionToolCallback),
	}
}

// Register registers a tool with the given function.
func (r *RegistryImpl) Register(tool prompts.Tool, callback FunctionToolCallback) error {
	funcTool := tool.GetFunctionTool()
	if utilx.IsNil(funcTool) {
		return ErrNotFunctionTool
	}
	r.tools[funcTool.Function.Name] = callback

	return nil
}

// Get returns the function for the given tool.
func (r *RegistryImpl) Get(name string) (FunctionToolCallback, bool) {
	callback, ok := r.tools[name]
	return callback, ok
}

// Unregister removes the given tool from the registry.
func (r *RegistryImpl) Unregister(tool prompts.Tool) error {
	funcTool := tool.GetFunctionTool()
	if utilx.IsNil(funcTool) {
		return ErrNotFunctionTool
	}
	delete(r.tools, funcTool.Function.Name)

	return nil
}
