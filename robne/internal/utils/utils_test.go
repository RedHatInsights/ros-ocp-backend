package utils

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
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
		{"ros-openshift-storage-20260501.csv", types.PayloadTypeUnknown},
		{"ros-openshift-vm-usage-20260501.csv", types.PayloadTypeUnknown},
		{"cm-openshift-pod-usage-202606.3.csv", types.PayloadTypeUnknown},
		{"readme.txt", types.PayloadTypeUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, DetermineCSVType(tc.file))
		})
	}
}

func TestReadCSVBodyFromUrl_TempFile(t *testing.T) {
	const body = "namespace,workload\napp,api\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "127.0.0.1")
	rc, err := ReadCSVBodyFromUrl(srv.URL + "/ros-openshift-container-202606.csv")
	require.NoError(t, err)
	t.Cleanup(func() { _ = rc.Close() })

	got, err := io.ReadAll(rc)
	require.NoError(t, err)
	assert.Equal(t, body, string(got))
}

func TestReadCSVBodyFromUrl_RejectsUnlistedHost(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com")
	_, err := ReadCSVBodyFromUrl("http://127.0.0.1/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}

func TestReadCSVBodyFromUrl_RejectsUserinfo(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "example.com")
	_, err := ReadCSVBodyFromUrl("http://user:pass@example.com/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "userinfo")
}

func TestReadCSVBodyFromUrl_RejectsRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/other.csv", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "127.0.0.1")
	_, err := ReadCSVBodyFromUrl(srv.URL)
	require.Error(t, err)
}

func TestReadCSVBodyFromUrl_RequiresAllowlist(t *testing.T) {
	t.Setenv("ROS_CSV_ALLOWED_HOSTS", "")
	_, err := ReadCSVBodyFromUrl("http://example.com/file.csv")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ROS_CSV_ALLOWED_HOSTS")
}

func TestIsBlockedDialIP(t *testing.T) {
	t.Parallel()
	assert.True(t, isBlockedDialIP(net.ParseIP("169.254.169.254")))
	assert.True(t, isBlockedDialIP(net.ParseIP("fe80::1")))
	assert.True(t, isBlockedDialIP(net.ParseIP("0.0.0.0")))
	assert.False(t, isBlockedDialIP(net.ParseIP("127.0.0.1")))
	assert.False(t, isBlockedDialIP(net.ParseIP("10.0.0.1")))
	assert.False(t, isBlockedDialIP(net.ParseIP("8.8.8.8")))
}
