package nats

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/zeiss/pkg/server"
)

// Heartbeat is a struct that holds the data for a JetStream heartbeat event.
type Heartbeat struct {
	// Agent is the name of the agent that sent the heartbeat.
	Agent string `json:"agent"`
	// Owner is the name of the owner of the agent.
	Owner string `json:"owner"`
	// Session is the name of the session that the agent is part of.
	Session string `json:"session"`
	// InstanceID is the ID of the instance that the agent is running on.
	InstanceID string `json:"instance_id"`
	// Timestamp is the time that the heartbeat was sent.
	Timestamp string `json:"ts"`
	// IntervalS is the interval in seconds between heartbeats.
	IntervalS int `json:"interval_s"`
}

var _ server.Listener = (*HeartbeatManager)(nil)

type livenessProbe struct {
	payload  Heartbeat
	lastSeen time.Time
}

// HeartbeatManager is a struct that manages the NATS heartbeat events.
type HeartbeatManager struct {
	nc            *nats.Conn
	sub           *nats.Subscription
	liveInstances sync.Map
	liveAgents    sync.Map
}

// NewHeartbeatManager creates a new HeartbeatManager.
func NewHeartbeatManager(nc *nats.Conn) *HeartbeatManager {
	return &HeartbeatManager{
		nc:            nc,
		liveInstances: sync.Map{},
		liveAgents:    sync.Map{},
	}
}

// Start starts the heartbeat manager.
func (m *HeartbeatManager) Start(ctx context.Context, ready server.ReadyFunc, run server.RunFunc) func() error {
	return func() error {
		msgs := make(chan *nats.Msg)

		sub, err := m.nc.ChanSubscribe("agents.hb.*.*.*", msgs)
		if err != nil {
			return err
		}

		defer sub.Unsubscribe() //nolint: errcheck
		m.sub = sub

		for msg := range msgs {
			var p Heartbeat
			if err := json.Unmarshal(msg.Data, &p); err != nil {
				continue // no-op
			}

			probe := &livenessProbe{
				payload:  p,
				lastSeen: time.Now(),
			}
			m.liveInstances.Store(p.InstanceID, probe)

			// TODO: implement extraction from agent subject
		}

		return nil
	}
}

// IsLive returns true if the given instance ID is currently live.
func (m *HeartbeatManager) IsLive(instanceID string) bool {
	v, ok := m.liveInstances.Load(instanceID)
	if !ok {
		return false
	}

	instance, ok := v.(*livenessProbe)
	if !ok {
		return false
	}

	// return false if the instance has not been seen since 3 intervals from the timestamp
	if time.Since(instance.lastSeen) > time.Duration(3*instance.payload.IntervalS) {
		return false
	}

	return ok
}
