// Package coreplugins registers the ROBNE CSV ingestors. Container and namespace
// only; GPU, node, PVC, VM, quota, SLO, and Kruize are not imported.
//
// Directory is core-plugins (vs plugin/ which holds the registry and dispatch).
package coreplugins

import (
	_ "github.com/redhatinsights/ros-ocp-backend/robne/internal/core-plugins/container"
	_ "github.com/redhatinsights/ros-ocp-backend/robne/internal/core-plugins/namespace"
)
