package prompts

// Prompt represents a prompt to be sent to the model.
type Prompt struct {
	// Model is the model for the chat completion request.
	Model string `json:"model"`
	// MaxTokens is the maximum number of tokens for the chat completion request.
	MaxTokens *int `json:"max_tokens,omitzero"`
	// Temperature is the sampling temperature
	Temperature *float32 `json:"temperature,omitzero"`
	// Stream is a flag to enable streaming
	Stream bool `json:"stream,omitempty"`
	// TopP is the nucleus sampling parameter
	TopP *float64 `json:"top_p,omitzero"`
	// TopK is the number of top tokens to sample from
	TopK *int `json:"top_k,omitzero"`
}

// NewPrompt returns a new Prompt with the given model.
func NewPrompt() *Prompt {
	return &Prompt{}
}
