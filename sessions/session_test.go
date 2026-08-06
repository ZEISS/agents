package sessions_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/zeiss/agents/sessions"
)

func TestNewSession(t *testing.T) {
	session := sessions.NewSession()
	require.NotNil(t, session)
	require.NotEmpty(t, session.ID())
}

func TestNewSessionWithID(t *testing.T) {
	id := uuid.New()

	session := sessions.NewSession(sessions.WithID(id))
	require.NotNil(t, session)
	require.Equal(t, id.String(), session.ID())
}
