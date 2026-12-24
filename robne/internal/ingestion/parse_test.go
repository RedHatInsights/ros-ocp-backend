package ingestion

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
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

func TestStreamParseContainerCSV_DoesNotBufferEntireInput(t *testing.T) {
	// Fail after a bounded prefix so a full-buffer-then-parse implementation
	// returns count=0, while a true stream parses some rows before the read error.
	full := buildContainerCSV(50)
	headerEnd := strings.IndexByte(full, '\n')
	require.Greater(t, headerEnd, 0)
	rowEnd := strings.IndexByte(full[headerEnd+1:], '\n')
	require.Greater(t, rowEnd, 0)
	// Header + first few rows only; remaining rows are present but unreadable.
	limit := headerEnd + 1 + (rowEnd+1)*3

	count, err := StreamParseContainerCSV(context.Background(), &errAfterN{
		r:     bytes.NewReader([]byte(full)),
		limit: limit,
	}, "org", "cluster")
	require.Error(t, err)
	assert.Greater(t, count, 0, "streaming parser must emit rows before exhausting the full input")
	assert.Less(t, count, 50, "read budget should stop before the full 50-row CSV")
}

// errAfterN allows reading at most limit bytes, then returns an error.
// A parser that ReadAlls first sees the error with zero rows processed.
type errAfterN struct {
	r     *bytes.Reader
	limit int
	read  int
}

func (e *errAfterN) Read(p []byte) (int, error) {
	if e.read >= e.limit {
		return 0, errors.New("read budget exceeded")
	}
	max := e.limit - e.read
	if len(p) > max {
		p = p[:max]
	}
	n, err := e.r.Read(p)
	e.read += n
	if n > 0 && e.read >= e.limit {
		return n, errors.New("read budget exceeded")
	}
	return n, err
}

var _ io.Reader = (*errAfterN)(nil)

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
