package agents

import (
	"context"
	"fmt"

	"github.com/zeiss/agents/sessions"
	"github.com/zeiss/agents/tools"
	"github.com/zeiss/agents/traces"
	"github.com/zeiss/prompts"
)

const (
	// DefaultMaxTurns is the default maximum number of turns for an agent.
	DefaultMaxTurns = 10
)

// Agent is an interface that defines the methods for an agent.
// The agent is a loop that runs until the context is done
// or the maximum number of turns is reached.
// Every run is idepodent and can be retried without side effects.
type Agent interface {
	// Name returns the name of the agent.
	Name() string
	// Instance returns an identifier for the agent instance. (§3.4).
	Instance() string
	// Owner is the metadata.owner value.
	Owner() string
	// Run runs the agent with the given context and messages.
	Run(ctx context.Context, msgs ...prompts.Input) (*Result, error)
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

// Opts are the options for creating an Agent.
// The options are used to configure the agent's behavior.
// The behavior should not be changed after the agent is created.
type Opts struct {
	// Prompts is the client for the agent.
	Prompts prompts.Client
	// Tools is the registry of tools for the agent.
	Tools tools.Registry
	// Tracer is the tracer for the agent.
	Tracer traces.Tracer
	// Session is the session for the agent.
	Session sessions.Session
	// MaxTurns is the maximum number of turns for the agent.
	MaxTurns int
}

// Opt is a functional option for configuring an Agent.
type Opt func(*Opts)

// DefaultOpts returns the default options for an Agent.
func DefaultOpts() *Opts {
	return &Opts{
		Tracer:   traces.Noop,
		MaxTurns: DefaultMaxTurns,
	}
}

// WithTools sets the tools for the agent.
func WithTools(tools tools.Registry) Opt {
	return func(opts *Opts) {
		opts.Tools = tools
	}
}

// WithTracer sets the tracer for the agent.
func WithTracer(tracer traces.Tracer) Opt {
	return func(opts *Opts) {
		opts.Tracer = tracer
	}
}

// WithMaxTurns sets the maximum number of turns for the agent.
func WithMaxTurns(maxTurns int) Opt {
	return func(opts *Opts) {
		opts.MaxTurns = maxTurns
	}
}

// WithPrompts sets the prompts for the agent.
func WithPrompts(prompts prompts.Client) Opt {
	return func(opts *Opts) {
		opts.Prompts = prompts
	}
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
	name       string
	instanceID string
	owner      string

	subagents map[string]Agent
	opts      *Opts
}

// New creates a new Agent with the given name and description.
func New(name, owner, instanceID string, opts ...Opt) *AgentImpl {
	options := DefaultOpts()

	for _, opt := range opts {
		opt(options)
	}

	agent := new(AgentImpl)
	agent.opts = options
	agent.name = name
	agent.owner = owner
	agent.instanceID = instanceID
	agent.subagents = make(map[string]Agent)

	return agent
}

// Name returns the name of the agent.
func (a *AgentImpl) Name() string {
	return a.name
}

// Owner returns the owner of the agent.
func (a *AgentImpl) Owner() string {
	return a.owner
}

// Instance returns the instance ID of the agent.
func (a *AgentImpl) Instance() string {
	return a.instanceID
}

// Run runs the agent with the given context and messages.
// This is a blocking call that waits for the agent to complete its task.
func (a *AgentImpl) Run(ctx context.Context, msgs ...prompts.Input) (*Result, error) {
	ctx, cancel := context.WithCancel(ctx) // fork the context
	defer cancel()

	result, err := a.run(ctx, msgs...)

	return result, err
}

func (a *AgentImpl) run(_ context.Context, _ ...prompts.Input) (*Result, error) {
	generation := 0
	for {
		generation++
	}
}
