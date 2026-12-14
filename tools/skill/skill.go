// Package skill provides the `skill` tool for the agents.
package skill

import (
	"github.com/zeiss/agents/skills"
)

// Opts holds the options for the `skill` tool.
type Opts struct {
	Catalog skills.Catalog
}

// Opt is a function that configures and returns the options for the `skill` tool.
type Opt func(*Opts)

// WithCatalog returns an Opt that sets the catalog for the `skill` tool.
func WithCatalog(catalog skills.Catalog) Opt {
	return func(opts *Opts) {
		opts.Catalog = catalog
	}
}

// Tool is the `skill` tool.
type Tool struct {
	opts *Opts
}

// New creates a new `skill` tool with the given options.
func New(opts ...Opt) *Tool {
	options := new(Opts)
	for _, opt := range opts {
		opt(options)
	}

	t := new(Tool)
	t.opts = options

	return t
}
