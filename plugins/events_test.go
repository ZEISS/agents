package plugins_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zeiss/agents/plugins"
)

func TestNewPluginEvent(t *testing.T) {
	event := &plugins.InitPluginEvent{}

	pluginEvent := plugins.NewPluginEvent(event)
	require.NotNil(t, pluginEvent)
	require.Equal(t, event, pluginEvent.Event)
	require.IsType(t, &plugins.InitPluginEvent{}, pluginEvent.Event)
}

func TestGetInitPluginEvent(t *testing.T) {
	event := &plugins.InitPluginEvent{}
	pluginEvent := plugins.NewPluginEvent(event)
	require.NotNil(t, pluginEvent)

	initEvent := pluginEvent.GetInitEvent()
	require.NotNil(t, initEvent)
}
