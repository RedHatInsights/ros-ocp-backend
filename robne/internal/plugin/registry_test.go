package plugin

import (
	"context"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubIngestor struct {
	BasePlugin
	name    string
	types   []string
	calls   int
	enabled bool
}

func (s *stubIngestor) Name() string                   { return s.name }
func (s *stubIngestor) Enabled() bool                  { return s.enabled && EnabledFor(s.name) }
func (s *stubIngestor) SupportedCSVTypes() []string    { return s.types }
func (s *stubIngestor) IngestCSV(context.Context, io.Reader, string, string) error {
	s.calls++
	return nil
}

func TestEnabledFor_AllowAndDeny(t *testing.T) {
	t.Setenv("ROS_ENABLED_PLUGINS", "namespace")
	t.Setenv("ROS_DISABLED_PLUGINS", "")
	assert.False(t, EnabledFor("container"))
	assert.True(t, EnabledFor("namespace"))

	t.Setenv("ROS_ENABLED_PLUGINS", "")
	t.Setenv("ROS_DISABLED_PLUGINS", "container")
	assert.False(t, EnabledFor("container"))
	assert.True(t, EnabledFor("namespace"))
}

func TestDispatchCSV_SingleIngestor(t *testing.T) {
	t.Setenv("ROS_ENABLED_PLUGINS", "")
	t.Setenv("ROS_DISABLED_PLUGINS", "")
	stub := &stubIngestor{name: "fixture", types: []string{"container"}, enabled: true}
	Register(stub)
	t.Cleanup(removePlugin(stub))

	handled, err := DispatchCSV(context.Background(), nil, "org", "cluster", "container")
	require.NoError(t, err)
	assert.True(t, handled)
	assert.Equal(t, 1, stub.calls)

	handled, err = DispatchCSV(context.Background(), nil, "org", "cluster", "namespace")
	require.NoError(t, err)
	assert.False(t, handled)
}

func TestDispatchCSV_DisabledPluginNotHandled(t *testing.T) {
	t.Setenv("ROS_ENABLED_PLUGINS", "")
	t.Setenv("ROS_DISABLED_PLUGINS", "fixture")
	stub := &stubIngestor{name: "fixture", types: []string{"namespace"}, enabled: true}
	Register(stub)
	t.Cleanup(removePlugin(stub))

	handled, err := DispatchCSV(context.Background(), nil, "org", "cluster", "namespace")
	require.NoError(t, err)
	assert.False(t, handled)
	assert.Equal(t, 0, stub.calls)
}

func removePlugin(target Plugin) func() {
	return func() {
		regMu.Lock()
		defer regMu.Unlock()
		kept := registry[:0]
		for _, p := range registry {
			if p != target {
				kept = append(kept, p)
			}
		}
		registry = kept
	}
}
