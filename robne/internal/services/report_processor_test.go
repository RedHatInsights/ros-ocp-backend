package services

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/types"
)

func TestProcessReport_PluginOn_DispatchesBoth(t *testing.T) {
	t.Setenv("ROS_ENABLED_PLUGINS", "")
	t.Setenv("ROS_DISABLED_PLUGINS", "")
	resetIngestCounters()

	srv := fixtureServer(t)
	msg := sampleKafkaMsg(
		srv.URL+"/ros-openshift-container-202608.csv",
		srv.URL+"/ros-openshift-namespace-202608.csv",
		srv.URL+"/ros-openshift-storage-202608.csv?X-Amz-Signature=secret",
	)
	require.NoError(t, ProcessReport(context.Background(), msg))
	assert.Equal(t, int64(2), csvDispatchHandled.Load())
	assert.Equal(t, int64(0), csvFallbackCalls.Load())
}

func TestProcessReport_PluginOff_FallbackStreamsBoth(t *testing.T) {
	t.Setenv("ROS_ENABLED_PLUGINS", "")
	t.Setenv("ROS_DISABLED_PLUGINS", "container,namespace")
	resetIngestCounters()

	srv := fixtureServer(t)
	msg := sampleKafkaMsg(
		srv.URL+"/ros-openshift-container-202608.csv",
		srv.URL+"/ros-openshift-namespace-202608.csv",
	)
	require.NoError(t, ProcessReport(context.Background(), msg))
	assert.Equal(t, int64(0), csvDispatchHandled.Load())
	assert.Equal(t, int64(2), csvFallbackCalls.Load())
}

func TestProcessReport_UnknownSkipped(t *testing.T) {
	resetIngestCounters()
	// No download attempted for unknown types — allowlist unused.
	require.NoError(t, ProcessReport(context.Background(), sampleKafkaMsg("https://example.com/ros-openshift-vm-usage-202608.csv?token=secret")))
	assert.Equal(t, int64(0), csvDispatchHandled.Load())
	assert.Equal(t, int64(0), csvFallbackCalls.Load())
}

func TestProcessReport_RejectsInvalidMessage(t *testing.T) {
	require.Error(t, ProcessReport(context.Background(), types.KafkaMsg{}))
}

func TestProcessReport_ContinuesAfterOneFileFails(t *testing.T) {
	t.Setenv("ROS_ENABLED_PLUGINS", "")
	t.Setenv("ROS_DISABLED_PLUGINS", "container,namespace")
	resetIngestCounters()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "namespace") {
			_, _ = io.WriteString(w, namespaceFixture)
			return
		}
		if strings.Contains(r.URL.Path, "container") {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", net.JoinHostPort(u.Hostname(), u.Port()))

	msg := sampleKafkaMsg(
		srv.URL+"/ros-openshift-container-202608.csv",
		srv.URL+"/ros-openshift-namespace-202608.csv",
	)
	err = ProcessReport(context.Background(), msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "report ingest: 1 of 2 file(s) failed")
	assert.Contains(t, err.Error(), "container CSV")
	assert.Contains(t, err.Error(), "fetch failed")
	assert.Contains(t, err.Error(), "ros-openshift-container-202608.csv")
	assert.NotContains(t, err.Error(), "namespace CSV")
	// Namespace still processed despite container fetch failure.
	assert.Equal(t, int64(0), csvDispatchHandled.Load())
	assert.Equal(t, int64(1), csvFallbackCalls.Load())
}

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "namespace") {
			_, _ = io.WriteString(w, namespaceFixture)
			return
		}
		if strings.Contains(r.URL.Path, "container") {
			_, _ = io.WriteString(w, containerFixture)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", net.JoinHostPort(u.Hostname(), u.Port()))
	return srv
}

func sampleKafkaMsg(files ...string) types.KafkaMsg {
	var msg types.KafkaMsg
	msg.Request_id = "req-1"
	msg.B64_identity = "aWRlbnRpdHk="
	msg.Metadata.Account = "acct"
	msg.Metadata.Org_id = "org-1"
	msg.Metadata.Source_id = "source-1"
	msg.Metadata.Cluster_uuid = "11111111-1111-1111-1111-111111111111"
	msg.Metadata.Cluster_alias = "cluster"
	msg.Files = files
	return msg
}

const containerFixture = "" +
	"namespace,workload,workload_type,container_name,pod,interval_start,interval_end,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg\n" +
	"app,api,deployment,api,api-0,2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,0.1,0.05,1048576,524288\n"

const namespaceFixture = "" +
	"interval_start,interval_end,namespace,cpu_request_namespace_sum,cpu_usage_namespace_avg,memory_request_namespace_sum,memory_usage_namespace_avg\n" +
	"2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,app,0.500,0.250,1073741824,536870912\n"
