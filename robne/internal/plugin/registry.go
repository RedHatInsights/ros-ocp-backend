package plugin

import (
	"os"
	"sort"
	"strings"
	"sync"
)

const (
	envEnabledPlugins  = "ROS_ENABLED_PLUGINS"
	envDisabledPlugins = "ROS_DISABLED_PLUGINS"
)

var (
	regMu    sync.RWMutex
	registry []Plugin
)

// Register appends a plugin. Call from plugin init().
func Register(p Plugin) {
	if p == nil {
		panic("plugin.Register: nil")
	}
	regMu.Lock()
	defer regMu.Unlock()
	registry = append(registry, p)
}

// Enabled returns active plugins sorted by priority, then name.
func Enabled() []Plugin {
	regMu.RLock()
	regCopy := make([]Plugin, len(registry))
	copy(regCopy, registry)
	regMu.RUnlock()

	var out []Plugin
	for _, p := range regCopy {
		if p.Enabled() {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority() != out[j].Priority() {
			return out[i].Priority() < out[j].Priority()
		}
		return out[i].Name() < out[j].Name()
	})
	return out
}

// ByTrait returns enabled plugins that implement trait T.
func ByTrait[T any]() []T {
	var out []T
	for _, p := range Enabled() {
		if t, ok := any(p).(T); ok {
			out = append(out, t)
		}
	}
	return out
}

// EnabledFor reports whether a plugin name is enabled.
// Non-empty ROS_ENABLED_PLUGINS is an allowlist; otherwise ROS_DISABLED_PLUGINS denies.
func EnabledFor(name string) bool {
	allow := parsePluginSet(os.Getenv(envEnabledPlugins))
	if len(allow) > 0 {
		return allow[name]
	}
	return !parsePluginSet(os.Getenv(envDisabledPlugins))[name]
}

func parsePluginSet(raw string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		if name := strings.TrimSpace(part); name != "" {
			out[name] = true
		}
	}
	return out
}
