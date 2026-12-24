// Package plugin is the ROBNE CSV ingest registry (container + namespace only).
package plugin

import (
	"context"
	"io"
)

// Plugin is registered and filtered by name via ROS_*_PLUGINS env vars.
type Plugin interface {
	Name() string
	Enabled() bool
	Priority() int
}

// BasePlugin defaults priority to 50.
type BasePlugin struct{}

func (BasePlugin) Priority() int { return 50 }

// CSVIngestor streams one CSV type. T2: parse only.
type CSVIngestor interface {
	Plugin
	SupportedCSVTypes() []string
	IngestCSV(ctx context.Context, r io.Reader, orgID, clusterUUID string) error
}
