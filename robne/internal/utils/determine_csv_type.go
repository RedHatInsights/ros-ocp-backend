package utils

import (
	"path/filepath"
	"strings"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/types"
)

// DetermineCSVType classifies a report filename. Only container and namespace
// ROS files are recognized. Every other report (storage, VM, GPU, quota, SLO,
// cost-management) returns the zero PayloadType; the processor skips it and
// frees the worker without downloading.
func DetermineCSVType(fileName string) types.PayloadType {
	base := filepath.Base(fileName)

	type rule struct {
		pattern string
		ptype   types.PayloadType
	}
	// Namespace patterns are listed before the shorter container token so a
	// namespace filename cannot be claimed by a container substring.
	rules := []rule{
		{"ros-openshift-namespace-", types.PayloadTypeNamespace},
		{"ros-openshift-container-", types.PayloadTypeContainer},
		{"ocp_ros_namespace", types.PayloadTypeNamespace},
		{"ocp_ros_usage", types.PayloadTypeContainer},
	}
	for _, r := range rules {
		if strings.HasPrefix(base, r.pattern) {
			return r.ptype
		}
	}
	// Contains fallback for UUID- or date-prefixed operator filenames
	// (e.g. "<uuid>-ros-openshift-container-202609.6.csv").
	for _, r := range rules {
		if strings.Contains(base, r.pattern) {
			return r.ptype
		}
	}
	return ""
}
