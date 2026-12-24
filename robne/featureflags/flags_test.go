package featureflags

import "testing"

func TestFlagRobneEnabledName(t *testing.T) {
	if FlagRobneEnabled != "rosocp.robne-enabled" {
		t.Fatalf("flag name = %q, want rosocp.robne-enabled", FlagRobneEnabled)
	}
}
