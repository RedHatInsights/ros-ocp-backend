package utils

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/types"
)

func TestDetermineCSVType_ContainerAndNamespaceOnly(t *testing.T) {
	t.Parallel()
	cases := []struct {
		file string
		want types.PayloadType
	}{
		{"ros-openshift-container-202606.csv", types.PayloadTypeContainer},
		{"/tmp/ros-openshift-container-202606.csv", types.PayloadTypeContainer},
		{"ocp_ros_usage.csv", types.PayloadTypeContainer},
		{"May-2026-uuid-ocp_ros_usage.csv", types.PayloadTypeContainer},
		{"8bdec72e-1611-4814-ae76-ac8d510999af-ros-openshift-container-202609.6.csv", types.PayloadTypeContainer},
		{"ros-openshift-namespace-20260501.csv", types.PayloadTypeNamespace},
		{"ocp_ros_namespace_usage.csv", types.PayloadTypeNamespace},
		{"May-2026-uuid-ocp_ros_namespace_usage.csv", types.PayloadTypeNamespace},
		{"ros-openshift-storage-20260501.csv", ""},
		{"ros-openshift-vm-usage-20260501.csv", ""},
		{"cm-openshift-pod-usage-202606.3.csv", ""},
		{"readme.txt", ""},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, DetermineCSVType(tc.file))
		})
	}
}

func allowHTTPTestServer(t *testing.T, srv *httptest.Server) {
	t.Helper()
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", net.JoinHostPort(u.Hostname(), u.Port()))
}

func TestReadCSVBodyFromUrl_TempFile(t *testing.T) {
	const body = "namespace,workload\napp,api\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	allowHTTPTestServer(t, srv)

	rc, err := ReadCSVBodyFromUrl(context.Background(), srv.URL+"/ros-openshift-container-202606.csv")
	require.NoError(t, err)
	t.Cleanup(func() { _ = rc.Close() })

	got, err := io.ReadAll(rc)
	require.NoError(t, err)
	assert.Equal(t, body, string(got))
}

func TestReadCSVBodyFromUrl_RejectsUnlistedHost(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com")
	_, err := ReadCSVBodyFromUrl(context.Background(), "http://127.0.0.1/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}

func TestReadCSVBodyFromUrl_RejectsUserinfo(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com")
	_, err := ReadCSVBodyFromUrl(context.Background(), "https://user:pass@example.com/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "userinfo")
}

func TestReadCSVBodyFromUrl_RejectsHTTPUnlessAllowed(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOW_HTTP", "")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com")
	_, err := ReadCSVBodyFromUrl(context.Background(), "http://example.com/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "https")
}

func TestReadCSVBodyFromUrl_RejectsNonDefaultPortOnBareHost(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com")
	_, err := ReadCSVBodyFromUrl(context.Background(), "http://example.com:9000/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}

func TestReadCSVBodyFromUrl_AllowsExplicitHostPort(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com:9000")
	_, err := validateCSVDownloadURL("http://example.com:9000/file.csv")
	require.NoError(t, err)
}

func TestReadCSVBodyFromUrl_RejectsRedirect(t *testing.T) {
	finalOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "should-not-be-fetched")
	}))
	t.Cleanup(finalOK.Close)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, finalOK.URL+"/other.csv", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	allowHTTPTestServer(t, srv)

	_, err := ReadCSVBodyFromUrl(context.Background(), srv.URL)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "redirects are disabled")
}

func TestReadCSVBodyFromUrl_RequiresAllowlist(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOW_HTTP", "true")
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "")
	_, err := ReadCSVBodyFromUrl(context.Background(), "http://example.com/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ROS_CSV_ALLOWED_HOSTS")
}

func TestReadCSVBodyFromUrl_HonorsCanceledContext(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	allowHTTPTestServer(t, srv)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := ReadCSVBodyFromUrl(ctx, srv.URL+"/ros-openshift-container-202606.csv")
		errCh <- err
	}()
	<-started
	cancel()
	err := <-errCh
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestIsBlockedDialIP(t *testing.T) {
	t.Parallel()
	assert.True(t, isBlockedDialIP(net.ParseIP("169.254.169.254")))
	assert.True(t, isBlockedDialIP(net.ParseIP("fe80::1")))
	assert.True(t, isBlockedDialIP(net.ParseIP("0.0.0.0")))
	assert.True(t, isBlockedDialIP(net.ParseIP("fd00:ec2::254")))
	assert.False(t, isBlockedDialIP(net.ParseIP("127.0.0.1")))
	assert.False(t, isBlockedDialIP(net.ParseIP("10.0.0.1")))
	assert.False(t, isBlockedDialIP(net.ParseIP("8.8.8.8")))
}

func TestSafeCSVURLForLog(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "bucket.example/report.csv",
		SafeCSVURLForLog("https://bucket.example/path/report.csv?X-Amz-Signature=secret"))
	assert.Equal(t, "bucket.example/report.csv",
		SafeCSVURLForLog("https://user:pass@bucket.example/report.csv?token=abc"))
}
