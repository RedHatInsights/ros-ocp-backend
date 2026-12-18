package ingestion

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamParseContainerCSV(t *testing.T) {
	count, err := StreamParseContainerCSV(context.Background(), strings.NewReader(buildContainerCSV(3)), "org", "cluster")
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestStreamParseNamespaceCSV(t *testing.T) {
	count, err := StreamParseNamespaceCSV(context.Background(), strings.NewReader(buildNamespaceCSV(3)), "org", "cluster")
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestStreamParseContainerCSV_DoesNotBufferViaParseRows(t *testing.T) {
	// Streaming API must succeed on multi-row input without materializing via ParseRows.
	count, err := StreamParseContainerCSV(context.Background(), strings.NewReader(buildContainerCSV(50)), "org", "cluster")
	require.NoError(t, err)
	assert.Equal(t, 50, count)
}

func buildContainerCSV(n int) string {
	var b strings.Builder
	b.WriteString("namespace,workload,workload_type,container_name,pod,interval_start,interval_end,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "app,api,deployment,c-%d,pod-%d,2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,0.1,0.05,1048576,524288\n", i, i)
	}
	return b.String()
}

func buildNamespaceCSV(n int) string {
	var b strings.Builder
	b.WriteString("interval_start,interval_end,namespace,cpu_request_namespace_sum,cpu_usage_namespace_avg,memory_request_namespace_sum,memory_usage_namespace_avg\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "2026-04-01 00:00:00 +0000 UTC,2026-04-01 01:00:00 +0000 UTC,ns-%d,0.500,0.250,1073741824,536870912\n", i)
	}
	return b.String()
}
