package nats

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	client "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"
	"github.com/zeiss/pkg/conv"
	"github.com/zeiss/pkg/server"
)

const (
	// DefaultHeartbeatInterval is the default heartbeat interval (8.2).
	DefaultHeartbeatInterval = 30 * time.Second
	// DefaultKeepaliveInterval is the default keepalive interval (6.4).
	DefaultKeepaliveInterval = 30 * time.Second
	// DefaultInactivityTimeout is the default inactivity timeout (6.4).
	DefaultInactivityTimeout = 60 * time.Second
	// DefaultDiscoveryTimeout is the default discovery timeout (6.4).
	DefaultDiscoveryTimeout = 2 * time.Second
	// DefaultStallTimeout is the default stall timeout (6.4).
	DefaultStallTimeout = 750 * time.Millisecond
)

var _ server.Listener = (*Server)(nil)

// ServerOpts holds options for configuring a Server.
type ServerOpts struct {
	// AgentID is the metadata.agent value advertised in the service (§3.2).
	AgentID string
	// Session is the optional metadata.session value (§3.2).
	Session string
	// Version is the harness implementation version (not the protocol version).
	Version string
	// MaxPayload is the human-readable max payload size for the prompt endpoint (§2.1).
	MaxPayload string
	// AttachmentsOk controls the attachments_ok endpoint metadata flag (§2.1).
	AttachmentsOk bool
	// HeartbeatInterval is the cadence of heartbeat publication (§8.2).
	HeartbeatInterval time.Duration
	// KeepaliveInterval is the cadence of mid-stream ack chunks (§6.4).
	KeepaliveInterval time.Duration
}

// ServerOpt is a function that configures a ServerOpts.
type ServerOpt func(*ServerOpts)

// DefaultServerOpts are the default options for a Server.
func DefaultServerOpts() *ServerOpts {
	return &ServerOpts{
		AgentID:           "carl",
		Version:           "0.1.0",
		MaxPayload:        "1MB",
		AttachmentsOk:     true,
		HeartbeatInterval: DefaultHeartbeatInterval,
		KeepaliveInterval: DefaultKeepaliveInterval,
	}
}

// WithAgentID sets the agent ID for the server.
func WithAgentID(agentID string) ServerOpt {
	return func(opts *ServerOpts) {
		opts.AgentID = agentID
	}
}

// WithSession sets the session for the server.
func WithSession(session string) ServerOpt {
	return func(opts *ServerOpts) {
		opts.Session = session
	}
}

// WithVersion sets the version for the server.
func WithVersion(version string) ServerOpt {
	return func(opts *ServerOpts) {
		opts.Version = version
	}
}

// WithMaxPayload sets the max payload for the server.
func WithMaxPayload(maxPayload string) ServerOpt {
	return func(opts *ServerOpts) {
		opts.MaxPayload = maxPayload
	}
}

// WithAttachmentsOk sets the attachments_ok flag for the server.
func WithAttachmentsOk(attachmentsOk bool) ServerOpt {
	return func(opts *ServerOpts) {
		opts.AttachmentsOk = attachmentsOk
	}
}

// WithHeartbeatInterval sets the heartbeat interval for the server.
func WithHeartbeatInterval(heartbeatInterval time.Duration) ServerOpt {
	return func(opts *ServerOpts) {
		opts.HeartbeatInterval = heartbeatInterval
	}
}

// WithKeepaliveInterval sets the keepalive interval for the server.
func WithKeepaliveInterval(keepaliveInterval time.Duration) ServerOpt {
	return func(opts *ServerOpts) {
		opts.KeepaliveInterval = keepaliveInterval
	}
}

// Server is a struct that holds the data for a NATS server.
type Server struct {
	nc    *client.Conn
	owner string
	name  string
	opts  *ServerOpts

	svc micro.Service
	wg  sync.WaitGroup
}

// NewServer creates a new NATS server with the given options.
func NewServer(opts ...ServerOpt) *Server {
	options := DefaultServerOpts()

	for _, opt := range opts {
		opt(options)
	}

	s := new(Server)
	s.opts = options

	return s
}

// Start implements the server.Listener interface.
func (s *Server) Start(ctx context.Context, ready server.ReadyFunc, run server.RunFunc) func() error {
	// schedule heartbeats
	run(s.startHeartbeats(ctx, "agents.hb.*.*.*", ""))

	return func() error {
		return nil
	}
}

// startHeartbeats publishes heartbeats on agents.hb.{agent}.{owner}.{name}
func (s *Server) startHeartbeats(ctx context.Context, subject string, instanceID string) func() error {
	return func() error {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		pub := func() error {
			heartbeat := s.createHeartbeat(instanceID)
			p, err := json.Marshal(heartbeat)
			if err != nil {
				return err
			}

			err = s.nc.Publish(subject, p)
			if err != nil {
				return err
			}
			return nil
		}

		if err := pub(); err != nil {
			return err
		}

		for {
			select {
			case <-ticker.C:
				if err := pub(); err != nil {
					return err
				}
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func (s *Server) createHeartbeat(instanceID string) *Heartbeat {
	return &Heartbeat{
		Agent:      "",
		Owner:      "",
		Session:    "",
		InstanceID: instanceID,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		IntervalS:  conv.Int(time.Second),
	}
}
