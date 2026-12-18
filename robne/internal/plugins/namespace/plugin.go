package namespace

import (
	"context"
	"io"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/ingestion"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/plugin"
)

type NamespacePlugin struct{ plugin.BasePlugin }

func init() { plugin.Register(&NamespacePlugin{}) }

func (p *NamespacePlugin) Name() string                { return "namespace" }
func (p *NamespacePlugin) Enabled() bool               { return plugin.EnabledFor(p.Name()) }
func (p *NamespacePlugin) Priority() int               { return 90 }
func (p *NamespacePlugin) SupportedCSVTypes() []string { return []string{"namespace"} }

func (p *NamespacePlugin) IngestCSV(ctx context.Context, r io.Reader, orgID, clusterUUID string) error {
	_, err := ingestion.StreamParseNamespaceCSV(ctx, r, orgID, clusterUUID)
	return err
}
