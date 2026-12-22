package featureflags

import (
	"github.com/Unleash/unleash-go-sdk/v5"
	"github.com/Unleash/unleash-go-sdk/v5/context"
)

// FlagRobneEnabled is the per-org Unleash flag for robne ingest and API routing.
const FlagRobneEnabled = "rosocp.robne-enabled"

func isRobneEnabled(orgID string) bool {
	if orgID == "" {
		return unleash.IsEnabled(FlagRobneEnabled)
	}

	ctx := context.Context{
		Properties: map[string]string{
			"orgId": orgID,
		},
	}
	return unleash.IsEnabled(FlagRobneEnabled, unleash.WithContext(ctx))
}

// Same flag is re-used for both below, individual unleash queries though

func IsRobneIngestEnabled(orgID string) bool {
	return isRobneEnabled(orgID)
}

func IsRobneAPIEnabled(orgID string) bool {
	return isRobneEnabled(orgID)
}
