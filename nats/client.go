package nats

import (
	"context"

	"github.com/nats-io/nats.go"
)

// Client discovery and prompts JetStream Agent Protocol agents.
type Client struct {
	nc   *nats.Conn
	opts *ClientOpts
}

// ClientOpts is a struct that holds options for configuring a Client.
type ClientOpts struct {
}

// ClientOpt is a function that configures a Client.
type ClientOpt func(*ClientOpts)

// NewClient creates a new client to establish a connection with the NATS server.
func NewClient(nc *nats.Conn, opts ...ClientOpt) *Client {
	options := new(ClientOpts)

	for _, opt := range opts {
		opt(options)
	}

	c := new(Client)
	c.nc = nc
	c.opts = options

	return c
}

// Request sends a request to the NATS server and returns the response.
func (c *Client) Request(ctx context.Context, agentInfo *AgentInfo) ([]byte, error) {
	return nil, nil
}
