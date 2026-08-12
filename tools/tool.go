package tools

// RunnerStrategy defines the strategy for executing a tool.
type RunnerStrategy int

const (
	// RunnerStrategyConcurrent represents a concurrent strategy for executing a tool.
	RunnerStrategyConcurrent RunnerStrategy = iota
	// RunnerStrategySequential represents a sequential strategy for executing a tool.
	RunnerStrategySequential
)

// Tooler is an interface for tools that can be used by agents.
type Tooler interface {
	// AsTool returns the tool as a Tool interface.
	AsTool(name, scription string) (Tool, error)
}

// Tool is an interface for tools that can be used by agents.
type Tool interface {
	// Name returns the name of the tool.
	Name() string
	// Description returns a brief description of the tool.
	Description() string
}

// NewTool creates a new ToolImpl with the given name and description.
func NewTool(name, description string) Tool {
	return &ToolImpl{
		name:        name,
		description: description,
	}
}

// ToolImpl is a struct that implements the Tool interface.
type ToolImpl struct {
	name        string
	description string
}

// Name returns the name of the tool.
func (t *ToolImpl) Name() string {
	return t.name
}

// Description returns a brief description of the tool.
func (t *ToolImpl) Description() string {
	return t.description
}
