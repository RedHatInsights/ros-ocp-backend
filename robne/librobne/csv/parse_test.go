package csv

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRows_HeaderNameBased(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"namespace,workload,workload_type,container_name,pod,interval_start,interval_end,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg",
		"app,api,deployment,api,api-0,2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,0.1,0.05,104857600,52428800",
	}, "\n")
	rows, skipped, err := ParseRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	require.Zero(t, skipped)
	require.Len(t, rows, 1)
	assert.Equal(t, "app", rows[0].Namespace)
	assert.Equal(t, int64(100), rows[0].CPURequestMC)
	assert.Equal(t, int64(50), rows[0].CPUUsageMC)
	assert.Equal(t, int64(102400), rows[0].MemRequestKiB)
	assert.Equal(t, time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), rows[0].IntervalStart)
}

func TestForEachRow_skipsBadNumericAndInvokesCallback(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"namespace,workload,workload_type,container_name,pod,interval_start,interval_end,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg",
		"app,api,deployment,api,api-0,2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,0.1,0.05,104857600,52428800",
		"app,api,deployment,api,api-1,2026-08-01 01:00:00 +0000 UTC,2026-08-01 02:00:00 +0000 UTC,NaN,0.05,104857600,52428800",
		"app,api,deployment,api,api-2,2026-08-01 02:00:00 +0000 UTC,2026-08-01 03:00:00 +0000 UTC,0.2,0.1,104857600,52428800",
	}, "\n")
	var got []Row
	skipped, err := ForEachRow(context.Background(), strings.NewReader(csvBody), func(row Row) error {
		got = append(got, row)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, skipped)
	require.Len(t, got, 2)
	assert.Equal(t, "api-0", got[0].Pod)
	assert.Equal(t, "api-2", got[1].Pod)
}

func TestForEachRow_CallbackErrorStopsBeforeLaterRows(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"namespace,workload,workload_type,container_name,pod,interval_start,interval_end,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg",
		"app,api,deployment,api,api-0,2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,0.1,0.05,104857600,52428800",
		"app,api,deployment,api,api-1,2026-08-01 01:00:00 +0000 UTC,2026-08-01 02:00:00 +0000 UTC,0.2,0.1,104857600,52428800",
	}, "\n")
	seen := 0
	_, err := ForEachRow(context.Background(), strings.NewReader(csvBody), func(row Row) error {
		seen++
		return assert.AnError
	})
	require.Error(t, err)
	assert.Equal(t, 1, seen)
}

func TestParseRows_MissingRequiredColumns(t *testing.T) {
	t.Parallel()
	_, _, err := ParseRows(strings.NewReader("interval_start,namespace\n2026-08-01 00:00:00,app\n"))
	var miss *MissingROSColumnsError
	require.ErrorAs(t, err, &miss)
	assert.Contains(t, miss.Error(), "not a ROS container CSV")
	assert.Contains(t, miss.Columns, "workload")
}

func TestParseRows_SkipsBadNumeric(t *testing.T) {
	t.Parallel()
	csvBody := niseHeader() + "\n" +
		niseRow("2026-08-01 00:00:00 +0000 UTC", "2026-08-01 01:00:00 +0000 UTC", "not-a-number", "0.05") + "\n" +
		niseRow("2026-08-01 01:00:00 +0000 UTC", "2026-08-01 02:00:00 +0000 UTC", "0.2", "0.1") + "\n"
	rows, skipped, err := ParseRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	assert.Equal(t, 1, skipped)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(200), rows[0].CPURequestMC)
}

func TestParseRows_AllRowsUnparseable(t *testing.T) {
	t.Parallel()
	csvBody := niseHeader() + "\n" +
		niseRow("2026-08-01 00:00:00 +0000 UTC", "2026-08-01 01:00:00 +0000 UTC", "not-a-number", "0.05") + "\n"
	rows, skipped, err := ParseRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	assert.Equal(t, 1, skipped)
	assert.Empty(t, rows)
}

func TestParseNamespaceRows_ValidRows(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"interval_start,interval_end,namespace,cpu_request_namespace_sum,cpu_limit_namespace_sum,cpu_usage_namespace_avg,cpu_usage_namespace_max,cpu_usage_namespace_min,cpu_throttle_namespace_avg,cpu_throttle_namespace_max,memory_request_namespace_sum,memory_limit_namespace_sum,memory_usage_namespace_avg,memory_usage_namespace_max,memory_usage_namespace_min,memory_rss_usage_namespace_avg,memory_rss_usage_namespace_max",
		"2026-03-20 00:00:00 +0000 UTC,2026-03-20 01:00:00 +0000 UTC,kube-system,0.500,1.000,0.250,0.400,0.100,0.010,0.020,1073741824,2147483648,536870912,805306368,268435456,268435456,536870912",
		"2026-03-20 01:00:00 +0000 UTC,2026-03-20 02:00:00 +0000 UTC,kube-system,0.600,1.200,0.300,0.500,0.150,0.020,0.040,1073741824,2147483648,536870912,805306368,268435456,268435456,536870912",
	}, "\n")
	rows, skipped, err := ParseNamespaceRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	require.Zero(t, skipped)
	require.Len(t, rows, 2)
	r := rows[0]
	assert.Equal(t, "kube-system", r.Namespace)
	assert.Equal(t, int64(500), r.CPURequestMC)
	assert.Equal(t, int64(1000), r.CPULimitMC)
	assert.Equal(t, int64(250), r.CPUUsageMC)
	assert.Equal(t, int64(400), r.CPUUsageMaxMC)
	assert.Equal(t, int64(100), r.CPUUsageMinMC)
	assert.Equal(t, int64(10), r.CPUThrottleAvgMC)
	assert.Equal(t, int64(20), r.CPUThrottleMaxMC)
	assert.Equal(t, int64(262144), r.MemUsageMinKiB)
	assert.Equal(t, int64(262144), r.MemRSSKiB)
	assert.Equal(t, int64(524288), r.MemRSSMaxKiB)
	assert.Equal(t, int64(1048576), r.MemRequestKiB)
	assert.Equal(t, int64(524288), r.MemUsageKiB)
	assert.Equal(t, int64(500), r.CPURequestHardMC)
	assert.Equal(t, int64(1073741824), r.MemoryRequestHardBytes)
	assert.Equal(t, time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC), r.IntervalStart)
}

func TestForEachNamespace_skipsBadTimestampAndInvokesCallback(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"interval_start,interval_end,namespace,cpu_request_namespace_sum,cpu_usage_namespace_avg,memory_request_namespace_sum,memory_usage_namespace_avg",
		"bad-date,2026-03-20 01:00:00 +0000 UTC,ns1,0.500,0.250,1073741824,536870912",
		"2026-03-20 01:00:00 +0000 UTC,2026-03-20 02:00:00 +0000 UTC,ns1,0.600,0.300,1073741824,536870912",
	}, "\n")
	var got []NamespaceRow
	skipped, err := ForEachNamespace(context.Background(), strings.NewReader(csvBody), func(row NamespaceRow) error {
		got = append(got, row)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, skipped)
	require.Len(t, got, 1)
	assert.Equal(t, int64(600), got[0].CPURequestMC)
}

func TestParseNamespaceRows_MissingRequiredColumn(t *testing.T) {
	t.Parallel()
	_, _, err := ParseNamespaceRows(strings.NewReader("interval_start,interval_end,namespace,cpu_request_namespace_sum\n"))
	var miss *MissingNamespaceColumnsError
	require.ErrorAs(t, err, &miss)
	assert.Contains(t, miss.Error(), "not a ROS namespace CSV")
	assert.Contains(t, miss.Columns, "cpu_usage_namespace_avg")
}

func TestParseNamespaceRows_EmptyCSV(t *testing.T) {
	t.Parallel()
	rows, skipped, err := ParseNamespaceRows(strings.NewReader(""))
	require.NoError(t, err)
	assert.Zero(t, skipped)
	assert.Nil(t, rows)
}

func TestParseNamespaceRows_OptionalColumnsAbsent(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"interval_start,interval_end,namespace,cpu_request_namespace_sum,cpu_usage_namespace_avg,memory_request_namespace_sum,memory_usage_namespace_avg",
		"2026-03-20 00:00:00 +0000 UTC,2026-03-20 01:00:00 +0000 UTC,ns-minimal,0.500,0.250,1073741824,536870912",
	}, "\n")
	rows, skipped, err := ParseNamespaceRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	require.Zero(t, skipped)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(0), rows[0].CPULimitMC)
	assert.Equal(t, int64(0), rows[0].CPUUsageMaxMC)
	assert.Equal(t, int64(0), rows[0].MemRSSKiB)
	assert.Empty(t, rows[0].QuotaName)
	assert.Zero(t, rows[0].CPURequestUsedMC)
	assert.Zero(t, rows[0].StorageRequestHardBytes)
	assert.Zero(t, rows[0].PodsHard)
}

func TestParseNamespaceRows_OptionalQuotaColumns(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"interval_start,interval_end,namespace,quota_name,cpu_request_namespace_sum,cpu_limit_namespace_sum,cpu_usage_namespace_avg,memory_request_namespace_sum,memory_limit_namespace_sum,memory_usage_namespace_avg,cpu_request_namespace_used,cpu_limit_namespace_used,memory_request_namespace_used,memory_limit_namespace_used,storage_request_namespace_hard,storage_request_namespace_used,pods_namespace_hard,pods_namespace_used,object_count_namespace_hard,object_count_namespace_used",
		"2026-03-20 00:00:00 +0000 UTC,2026-03-20 01:00:00 +0000 UTC,app,compute-resources,2.000,4.000,0.250,2147483648,4294967296,536870912,1.000,2.000,1073741824,2147483648,10737418240,5368709120,20,8,50,12",
	}, "\n")
	rows, skipped, err := ParseNamespaceRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	require.Zero(t, skipped)
	require.Len(t, rows, 1)
	r := rows[0]
	assert.Equal(t, "app", r.Namespace)
	assert.Equal(t, "compute-resources", r.QuotaName)
	assert.Equal(t, int64(2000), r.CPURequestMC)
	assert.Equal(t, int64(4000), r.CPULimitMC)
	assert.Equal(t, int64(1000), r.CPURequestUsedMC)
	assert.Equal(t, int64(2000), r.CPULimitUsedMC)
	assert.Equal(t, int64(1073741824), r.MemoryRequestUsedBytes)
	assert.Equal(t, int64(2147483648), r.MemoryLimitUsedBytes)
	assert.Equal(t, int64(10737418240), r.StorageRequestHardBytes)
	assert.Equal(t, int64(5368709120), r.StorageRequestUsedBytes)
	assert.Equal(t, int64(20), r.PodsHard)
	assert.Equal(t, int64(8), r.PodsUsed)
	assert.Equal(t, int64(50), r.ObjectCountHard)
	assert.Equal(t, int64(12), r.ObjectCountUsed)
}

func TestParseEmptyUsageSurvivesWithRestarts(t *testing.T) {
	t.Parallel()
	csvBody := strings.Join([]string{
		"namespace,workload,workload_type,container_name,pod,interval_start,interval_end,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg,restart_count",
		"app,api,deployment,api,api-0,2026-08-01 00:00:00 +0000 UTC,2026-08-01 01:00:00 +0000 UTC,0.1,,104857600,,3",
	}, "\n")
	rows, skipped, err := ParseRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	require.Zero(t, skipped)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(0), rows[0].CPUUsageMC)
	assert.Equal(t, int64(0), rows[0].MemUsageKiB)
	assert.Equal(t, int64(3), rows[0].RestartCount)
}

func TestCoreToMillicores_RejectsNonFiniteAndOverflow(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"NaN", "Inf", "+Inf", "-Inf", "1e308"} {
		_, err := coreToMillicores(s)
		require.Error(t, err, "input %q", s)
	}
	v, err := coreToMillicores("0.25")
	require.NoError(t, err)
	assert.Equal(t, int64(250), v)
}

func TestBytesToKiB_RejectsNonFiniteAndOverflow(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"NaN", "Inf", "1e308"} {
		_, err := bytesToKiB(s)
		require.Error(t, err, "input %q", s)
	}
	v, err := bytesToKiB("1048576")
	require.NoError(t, err)
	assert.Equal(t, int64(1024), v)
}

func TestParseInt64Field_RejectsNonFiniteAndOverflow(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"NaN", "Inf", "1e308", "-1"} {
		_, err := parseInt64Field(s)
		require.Error(t, err, "input %q", s)
	}
	v, err := parseInt64Field("42")
	require.NoError(t, err)
	assert.Equal(t, int64(42), v)
}

func TestOptionalRoundedInt_RejectsNonFiniteAndOverflow(t *testing.T) {
	t.Parallel()
	assert.Equal(t, int64(0), optionalRoundedInt([]string{"NaN"}, 0))
	assert.Equal(t, int64(0), optionalRoundedInt([]string{"Inf"}, 0))
	assert.Equal(t, int64(0), optionalRoundedInt([]string{"1e308"}, 0))
	assert.Equal(t, int64(3), optionalRoundedInt([]string{"2.6"}, 0))
}

func TestParseRows_SkipsOverflowNumeric(t *testing.T) {
	t.Parallel()
	csvBody := niseHeader() + "\n" +
		niseRow("2026-08-01 00:00:00 +0000 UTC", "2026-08-01 01:00:00 +0000 UTC", "1e308", "0.05") + "\n" +
		niseRow("2026-08-01 01:00:00 +0000 UTC", "2026-08-01 02:00:00 +0000 UTC", "0.2", "0.1") + "\n"
	rows, skipped, err := ParseRows(strings.NewReader(csvBody))
	require.NoError(t, err)
	assert.Equal(t, 1, skipped)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(200), rows[0].CPURequestMC)
}

func niseHeader() string {
	return "interval_start,interval_end,namespace,workload,workload_type,container_name,pod,cpu_request_container_avg,cpu_usage_container_avg,memory_request_container_avg,memory_usage_container_avg"
}

func niseRow(start, end, cpuReq, cpuUse string) string {
	var b bytes.Buffer
	b.WriteString(start)
	b.WriteByte(',')
	b.WriteString(end)
	b.WriteString(",app,api,deployment,api,api-0,")
	b.WriteString(cpuReq)
	b.WriteByte(',')
	b.WriteString(cpuUse)
	b.WriteString(",104857600,52428800")
	return b.String()
}
