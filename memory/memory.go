// Package memory provides memory management for agents.
package memory

import (
	"context"

	"github.com/zeiss/prompts"
)

// Memory is the interface for memory management.
type Memory interface {
	// Store stores the given messages in the memory.
	Store(ctx context.Context, messages []prompts.Prompt) error
	// Get retrieves the messages from the memory.
	Get(ctx context.Context, limit int) ([]prompts.Prompt, error)
	// Search searches the memory for messages matching the given query.
	Search(ctx context.Context, query string, limit int) ([]prompts.Prompt, error)
	// Clear clears the memory.
	Clear(ctx context.Context) error
}
