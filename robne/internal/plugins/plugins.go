// Package plugins registers the ROBNE CSV ingestors. Container and namespace
// only; GPU, node, PVC, VM, quota, SLO, and Kruize are not imported.
package plugins

import (
	_ "github.com/redhatinsights/ros-ocp-backend/robne/internal/plugins/container"
	_ "github.com/redhatinsights/ros-ocp-backend/robne/internal/plugins/namespace"
)
