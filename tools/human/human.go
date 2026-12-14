// Package human provides the human interaction tool for the agent.
package human

const (
	// ToolName is the name of the human interaction tool.
	ToolName = "human_feedback"
	// ToolDescription is the description of the human interaction tool.
	ToolDescription = "Use this tool to ask the user one or more structured questions and collect the answers."
)

// Input defines the human interaction requested input.
type Input struct {
	Feedback []Feedback `json:"feedback" jsonschema:"description=The feedback to be collected from the user."`
}

// Feedback defines the feedback to be collected from the user.
type Feedback struct {
	// Header is the question to be asked to the user.
	//nolint
	Header string `json:"header" jsonschema:"description=A short label (max. 100 characters) to identify the feedback question."`
	// Question is the question to be asked to the user.
	Question string `json:"question" jsonschema:"description=The question to be asked to the human."`
	// MultiSelect is a flag indicating whether the answer should be multi-select.
	MultiSelect bool `json:"multi_select" jsonschema:"description=Whether the answer should be multi-select."`
	// Choices are the choices available to the user.
	Choices []Choice `json:"choices" jsonschema:"description=The choices available to the user."`
}

// Choice defines a choice available to the user.
type Choice struct {
	// Label is the label of the choice.
	Label string `json:"label" jsonschema:"description=The label of the choice."`
	// Description is the description of the choice.
	Description string `json:"description" jsonschema:"description=The description of the choice."`
}

// Answers defines the answers collected from the user.
type Answers struct {
	// Choices are the choices selected by the user.
	Choices []Choice `json:"choices" jsonschema:"description=The choices selected by the user."`
	// Other is the other answer provided by the user.
	Other string `json:"other" jsonschema:"description=The other answer provided by the user."`
}
