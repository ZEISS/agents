package agents

import (
	"context"

	"github.com/zeiss/pkg/server"
	"github.com/zeiss/prompts"
)

// Agent is an interface that defines the methods for a chat agent.
type Agent interface {
	// Name returns the name of the agent.
	Name() string
	// Description returns the description of the agent.
	Description() string
	// MaxIterations returns the maximum number of iterations for the agent.
	MaxIterations(maxIterations ...int) int
}

var _ server.Listener = (*AgentImpl)(nil)

// AgentImpl runs a chat loop.
type AgentImpl struct {
	name        string
	description string
	client      prompts.Client

	maxIterations int
	handoffs      map[string]*AgentImpl
}

// New creates a new Agent with the given name and description.
func New(client prompts.Client, name, description string) *AgentImpl {
	return &AgentImpl{
		name:          name,
		description:   description,
		client:        client,
		maxIterations: 0,
		handoffs:      make(map[string]*AgentImpl),
	}
}

// Start starts the using server.Listener.
func (a *AgentImpl) Start(ctx context.Context, ready server.ReadyFunc, run server.RunFunc) func() error {
	return func() error {
		return nil
	}
}
