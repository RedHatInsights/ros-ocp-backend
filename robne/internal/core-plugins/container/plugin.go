package container

import (
	"context"
	"io"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/ingestion"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/plugin"
)

type ContainerPlugin struct{ plugin.BasePlugin }

func init() { plugin.Register(&ContainerPlugin{}) }

func (p *ContainerPlugin) Name() string                { return "container" }
func (p *ContainerPlugin) Enabled() bool               { return plugin.EnabledFor(p.Name()) }
func (p *ContainerPlugin) Priority() int               { return 10 }
func (p *ContainerPlugin) SupportedCSVTypes() []string { return []string{"container"} }

func (p *ContainerPlugin) IngestCSV(ctx context.Context, r io.Reader, orgID, clusterUUID string) error {
	_, err := ingestion.StreamParseContainerCSV(ctx, r, orgID, clusterUUID)
	return err
}
