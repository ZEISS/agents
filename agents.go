package agents

import (
	"context"
	"fmt"

	"github.com/zeiss/agents/memory"
	"github.com/zeiss/agents/traces"
	"github.com/zeiss/pkg/slices"
	"github.com/zeiss/prompts"
)

const (
	DefaultMaxTurns = 10
)

// Agent is an interface that defines the methods for a chat agent.
type Agent interface {
	// Name returns the name of the agent.
	Name() string
	// Description returns the description of the agent.
	Description() string
	// Memory returns the memory of the agent.
	Memory(memory ...memory.Memory) memory.Memory
	// MaxTurns sets and returns the maximum number of turns for the agent.
	MaxTurns(maxTurns ...int) int
	// Tools is adding tools to the agent.
	Tools(tools ...prompts.Tool) []prompts.Tool
	// Tracer sets and returns the tracer for the agent.
	Tracer(tracer traces.Tracer) traces.Tracer
	// Wait is waiting for the agent to complete its task.
	Wait(ctx context.Context, msgs ...prompts.Input) (*Result, error)
}

// AgentError is an error that occurs when running an agent.
type AgentError struct {
	Err error
}

// Error implements the error interface for AgentError.
func (e *AgentError) Error() string {
	return fmt.Sprintf("agents: %s", e.Err)
}

// Unwrap returns the underlying error of the AgentError.
func (e *AgentError) Unwrap() error {
	return e.Err
}

// NewAgentError creates a new AgentError with the given error.
func NewAgentError(err error) *AgentError {
	return &AgentError{Err: err}
}

// Result is the result of running an agent.
type Result struct {
	// Output is the output of the agent.
	Output []prompts.Output
	// SubAgents are the agents that have been spawned to do work.
	SubAgents []*Agent
}

var _ Agent = (*AgentImpl)(nil)

// AgentImpl runs a chat loop.
type AgentImpl struct {
	name        string
	description string
	client      prompts.Client

	memory   memory.Memory
	maxTurns int
	handoffs map[string]*AgentImpl
	tools    []prompts.Tool

	tracer traces.Tracer
}

// New creates a new Agent with the given name and description.
func New(client prompts.Client, name, description string) *AgentImpl {
	agent := new(AgentImpl)

	agent.handoffs = make(map[string]*AgentImpl)
	agent.tools = make([]prompts.Tool, 0)
	agent.tracer = traces.Noop

	return agent
}

// Wait waits for the agent to complete its task.
func (a *AgentImpl) Wait(ctx context.Context, msgs ...prompts.Input) (*Result, error) {
	ctx, cancel := context.WithCancel(ctx) // fork the context
	defer cancel()

	result, err := a.run(ctx, msgs...)
	return result, err
}

func (a *AgentImpl) run(ctx context.Context, msgs ...prompts.Input) (*Result, error) {
	generation := 0
	for {
		generation++
	}
}

// MaxTurns sets and returns the maximum number of turns for the agent.
func (a *AgentImpl) MaxTurns(maxTurns ...int) int {
	if slices.GreaterThen(0, maxTurns...) {
		return a.maxTurns
	}
	a.maxTurns = slices.First(maxTurns...)

	return a.maxTurns
}

// Memory sets the memory of the agent and returns
func (a *AgentImpl) Memory(memory ...memory.Memory) memory.Memory {
	if slices.GreaterThen(0, memory...) {
		return a.memory
	}
	a.memory = slices.First(memory...)
	return a.memory
}

// Tracer sets and returns the tracer for the agent.
func (a *AgentImpl) Tracer(tracer traces.Tracer) traces.Tracer {
	if tracer == nil {
		return a.tracer
	}
	a.tracer = tracer
	return a.tracer
}

// Tools adds tools to the agent.
func (a *AgentImpl) Tools(tools ...prompts.Tool) []prompts.Tool {
	a.tools = slices.Append(a.tools, tools...)
	return a.tools
}

// Description returns the description of the agent.
func (a *AgentImpl) Description() string {
	return a.description
}

// Name returns the name of the agent.
func (a *AgentImpl) Name() string {
	return a.name
}
