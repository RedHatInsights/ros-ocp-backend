package csv

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

var (
	errInvalidCoreValue  = errors.New("invalid CPU core value")
	errNegativeCoreValue = errors.New("negative CPU core value")
	errInvalidByteValue  = errors.New("invalid byte value")
	errNegativeByteValue = errors.New("negative byte value")
)

// MissingROSColumnsError lists required ROS headers that were absent.
type MissingROSColumnsError struct {
	Columns []string
}

func (e *MissingROSColumnsError) Error() string {
	return fmt.Sprintf("not a ROS container CSV (missing columns: %s)", strings.Join(e.Columns, ", "))
}

// MissingNamespaceColumnsError lists required namespace ROS headers that were absent.
type MissingNamespaceColumnsError struct {
	Columns []string
}

func (e *MissingNamespaceColumnsError) Error() string {
	return fmt.Sprintf("not a ROS namespace CSV (missing columns: %s)", strings.Join(e.Columns, ", "))
}

type columnIndex struct {
	intervalStart, intervalEnd                            int
	namespace, workloadName, workloadType                 int
	containerName, pod, node                              int
	clusterID, instanceType, arch                         int
	cpuRequest, cpuLimit, cpuUsage, cpuThrottle           int
	memRequest, memLimit, memUsage, memRSS                int
	oomCount, restartCount, workloadPodCount              int
	nodePressureMemory, nodePressureDisk, nodePressurePID int
	desiredReplicas, availableReplicas                    int
	acceleratorModelName                                  int
	nodeCapacityCPU, nodeCapacityMem                      int
	nodeAllocCPU, nodeAllocMem, nodeAllocGPU              int
	nodePodCapacity, machinesetName                       int
	nodeRole                                              int
	acceleratorProfileName                                int
	fbMin, fbMax, fbAvg                                   int
	tensorMin, tensorMax, tensorAvg                       int
	dramMin, dramMax, dramAvg                             int
	smMin, smMax, smAvg                                   int
	gpuUUID                                               int
}

func newColumnIndex() columnIndex {
	return columnIndex{
		intervalStart: -1, intervalEnd: -1, namespace: -1, workloadName: -1,
		workloadType: -1, containerName: -1, pod: -1, node: -1,
		clusterID: -1, instanceType: -1, arch: -1,
		cpuRequest: -1, cpuLimit: -1, cpuUsage: -1, cpuThrottle: -1,
		memRequest: -1, memLimit: -1, memUsage: -1, memRSS: -1,
		oomCount: -1, restartCount: -1, workloadPodCount: -1, desiredReplicas: -1, availableReplicas: -1,
		nodePressureMemory: -1, nodePressureDisk: -1, nodePressurePID: -1,
		acceleratorModelName: -1,
		nodeCapacityCPU:      -1, nodeCapacityMem: -1,
		nodeAllocCPU: -1, nodeAllocMem: -1, nodeAllocGPU: -1,
		nodePodCapacity: -1, machinesetName: -1,
		nodeRole:               -1,
		acceleratorProfileName: -1,
		fbMin:                  -1, fbMax: -1, fbAvg: -1,
		tensorMin: -1, tensorMax: -1, tensorAvg: -1,
		dramMin: -1, dramMax: -1, dramAvg: -1,
		smMin: -1, smMax: -1, smAvg: -1,
		gpuUUID: -1,
	}
}

func buildColumnIndex(header []string) (columnIndex, error) {
	idx := newColumnIndex()
	for i, col := range header {
		switch strings.TrimSpace(col) {
		case "interval_start":
			idx.intervalStart = i
		case "interval_end":
			idx.intervalEnd = i
		case "namespace":
			idx.namespace = i
		case "workload":
			idx.workloadName = i
		case "workload_type":
			idx.workloadType = i
		case "container_name":
			idx.containerName = i
		case "pod":
			idx.pod = i
		case "node":
			idx.node = i
		case "node_capacity_cpu_cores":
			idx.nodeCapacityCPU = i
		case "node_capacity_memory_bytes":
			idx.nodeCapacityMem = i
		case "node_allocatable_cpu_cores":
			idx.nodeAllocCPU = i
		case "node_allocatable_memory_bytes":
			idx.nodeAllocMem = i
		case "node_allocatable_gpu_count":
			idx.nodeAllocGPU = i
		case "node_capacity_pods", "pod_capacity", "node_pod_capacity":
			idx.nodePodCapacity = i
		case "machineset_name", "machine_set", "machine_set_name":
			idx.machinesetName = i
		case "node_role", "node-role":
			idx.nodeRole = i
		case "cluster_id", "cluster_uuid":
			idx.clusterID = i
		case "instance_type":
			idx.instanceType = i
		case "node_architecture", "architecture", "arch":
			idx.arch = i
		case "cpu_request_container_avg":
			idx.cpuRequest = i
		case "cpu_limit_container_avg":
			idx.cpuLimit = i
		case "cpu_usage_container_avg":
			idx.cpuUsage = i
		case "cpu_throttle_container_avg":
			idx.cpuThrottle = i
		case "memory_request_container_avg":
			idx.memRequest = i
		case "memory_limit_container_avg":
			idx.memLimit = i
		case "memory_usage_container_avg":
			idx.memUsage = i
		case "memory_rss_usage_container_avg":
			idx.memRSS = i
		case "oom_count":
			idx.oomCount = i
		case "restart_count":
			idx.restartCount = i
		case "node_pressure_memory":
			idx.nodePressureMemory = i
		case "node_pressure_disk":
			idx.nodePressureDisk = i
		case "node_pressure_pid":
			idx.nodePressurePID = i
		case "workload_pod_count":
			idx.workloadPodCount = i
		case "desired_replicas":
			idx.desiredReplicas = i
		case "available_replicas":
			idx.availableReplicas = i
		case "accelerator_model_name":
			idx.acceleratorModelName = i
		case "accelerator_profile_name":
			idx.acceleratorProfileName = i
		case "accelerator_frame_buffer_usage_min":
			idx.fbMin = i
		case "accelerator_frame_buffer_usage_max":
			idx.fbMax = i
		case "accelerator_frame_buffer_usage_avg":
			idx.fbAvg = i
		case "tensor_pipe_active_min":
			idx.tensorMin = i
		case "tensor_pipe_active_max":
			idx.tensorMax = i
		case "tensor_pipe_active_avg":
			idx.tensorAvg = i
		case "dram_active_min":
			idx.dramMin = i
		case "dram_active_max":
			idx.dramMax = i
		case "dram_active_avg":
			idx.dramAvg = i
		case "sm_active_min":
			idx.smMin = i
		case "sm_active_max":
			idx.smMax = i
		case "sm_active_avg":
			idx.smAvg = i
		case "gpu_uuid":
			idx.gpuUUID = i
		}
	}
	var missing []string
	required := []struct {
		name string
		val  int
	}{
		{"interval_start", idx.intervalStart},
		{"interval_end", idx.intervalEnd},
		{"namespace", idx.namespace},
		{"workload", idx.workloadName},
		{"workload_type", idx.workloadType},
		{"container_name", idx.containerName},
		{"pod", idx.pod},
		{"cpu_request_container_avg", idx.cpuRequest},
		{"cpu_usage_container_avg", idx.cpuUsage},
		{"memory_request_container_avg", idx.memRequest},
		{"memory_usage_container_avg", idx.memUsage},
	}
	for _, r := range required {
		if r.val < 0 {
			missing = append(missing, r.name)
		}
	}
	if len(missing) > 0 {
		return idx, &MissingROSColumnsError{Columns: missing}
	}
	return idx, nil
}

// ForEachRow parses a ROS container CSV one record at a time without retaining
// the full file. The callback receives each successfully parsed row. Bad
// numeric/timestamp rows are skipped (counted in skipped). Structural CSV
// errors still fail. ctx is checked every 10_000 successfully parsed rows
// (same cadence as processor ingest). A nil ctx is treated as Background.
//
// The operator must not import this package (ADR-0305).
func ForEachRow(ctx context.Context, r io.Reader, fn func(Row) error) (skipped int, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reader := csv.NewReader(r)
	reader.ReuseRecord = true
	header, err := reader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return 0, nil
		}
		return 0, fmt.Errorf("reading header: %w", err)
	}
	idx, err := buildColumnIndex(header)
	if err != nil {
		return 0, err
	}
	accepted := 0
	lineNum := 1
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return skipped, nil
		}
		if err != nil {
			return skipped, fmt.Errorf("reading line %d: %w", lineNum+1, err)
		}
		lineNum++
		row, parseErr := parseRecord(record, idx)
		if parseErr != nil {
			skipped++
			continue
		}
		if err := fn(row); err != nil {
			return skipped, err
		}
		accepted++
		if accepted%10000 == 0 {
			if err := ctx.Err(); err != nil {
				return skipped, err
			}
		}
	}
}

// ParseRows reads a ROS container CSV into a slice. Bad numeric/timestamp rows
// are skipped (counted in skipped), not a parse error. Structural CSV errors
// still fail. CLI batch load uses this; processor ingest uses ForEachRow.
func ParseRows(r io.Reader) (rows []Row, skipped int, err error) {
	rows = make([]Row, 0, 256)
	skipped, err = ForEachRow(context.Background(), r, func(row Row) error {
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return rows, skipped, nil
}

func parseRecord(record []string, idx columnIndex) (Row, error) {
	var row Row
	var err error
	row.IntervalStart, err = parseFlexibleTimestamp(cell(record, idx.intervalStart))
	if err != nil {
		return row, err
	}
	row.IntervalEnd, err = parseFlexibleTimestamp(cell(record, idx.intervalEnd))
	if err != nil {
		return row, err
	}
	row.Namespace = cell(record, idx.namespace)
	row.WorkloadName = cell(record, idx.workloadName)
	row.WorkloadType = strings.ToLower(cell(record, idx.workloadType))
	row.ContainerName = cell(record, idx.containerName)
	row.Pod = cell(record, idx.pod)
	row.Node = cell(record, idx.node)
	row.ClusterID = cell(record, idx.clusterID)
	row.InstanceType = cell(record, idx.instanceType)
	row.Arch = cell(record, idx.arch)
	row.GPUModel = cell(record, idx.acceleratorModelName)
	row.GPUProfile = cell(record, idx.acceleratorProfileName)
	row.GPUUUID = cell(record, idx.gpuUUID)
	row.MachineSetName = cell(record, idx.machinesetName)
	row.NodeRole = cell(record, idx.nodeRole)
	row.NodeCapacityCPUMC = optionalCoreToMC(record, idx.nodeCapacityCPU)
	row.NodeCapacityMemKiB = optionalBytesToKiB(record, idx.nodeCapacityMem)
	row.NodeAllocatableCPUMC = optionalCoreToMC(record, idx.nodeAllocCPU)
	row.NodeAllocatableMemKiB = optionalBytesToKiB(record, idx.nodeAllocMem)
	row.NodeAllocatableGPUCount = optionalRoundedInt(record, idx.nodeAllocGPU)
	row.NodePodCapacity = optionalRoundedInt(record, idx.nodePodCapacity)
	row.FBUsageMinMiB = optionalFloat(record, idx.fbMin)
	row.FBUsageMaxMiB = optionalFloat(record, idx.fbMax)
	row.FBUsageAvgMiB = optionalFloat(record, idx.fbAvg)
	row.TensorPipeMin = optionalFloat(record, idx.tensorMin)
	row.TensorPipeMax = optionalFloat(record, idx.tensorMax)
	row.TensorPipeAvg = optionalFloat(record, idx.tensorAvg)
	row.DRAMActiveMin = optionalFloat(record, idx.dramMin)
	row.DRAMActiveMax = optionalFloat(record, idx.dramMax)
	row.DRAMActiveAvg = optionalFloat(record, idx.dramAvg)
	row.SMActiveMin = optionalFloat(record, idx.smMin)
	row.SMActiveMax = optionalFloat(record, idx.smMax)
	row.SMActiveAvg = optionalFloat(record, idx.smAvg)

	// Requests are optional (empty means zero): request-less containers are
	// legitimate workloads (e.g. agent addons ship usage with no CPU
	// request), and the engine recommends requests from usage percentiles,
	// so the row must survive with the unset sentinel. Same convention as
	// the namespace parser. Malformed non-empty values still skip the row.
	if s := cell(record, idx.cpuRequest); s != "" {
		row.CPURequestMC, err = coreToMillicores(s)
		if err != nil {
			return row, err
		}
	}
	// Empty usage means Prometheus observed no running samples in the window
	// (e.g. crashlooping containers alive seconds per 15m). Treat as zero so
	// the row (and its restart signal) survives; the crash-loop gate withholds
	// downsize on churning workloads.
	if s := cell(record, idx.cpuUsage); s != "" {
		row.CPUUsageMC, err = coreToMillicores(s)
		if err != nil {
			return row, err
		}
	}
	if s := cell(record, idx.cpuLimit); s != "" {
		row.CPULimitMC, err = coreToMillicores(s)
		if err != nil {
			return row, err
		}
	}
	if s := cell(record, idx.cpuThrottle); s != "" {
		row.CPUThrottleMC, err = coreToMillicores(s)
		if err != nil {
			return row, err
		}
	}
	// Same empty-means-unset convention as the CPU request above.
	if s := cell(record, idx.memRequest); s != "" {
		row.MemRequestKiB, err = bytesToKiB(s)
		if err != nil {
			return row, err
		}
	}
	// Same rationale as empty CPU usage above: no observed samples
	// in-window is zero usage, not a malformed row.
	if s := cell(record, idx.memUsage); s != "" {
		row.MemUsageKiB, err = bytesToKiB(s)
		if err != nil {
			return row, err
		}
	}
	if s := cell(record, idx.memLimit); s != "" {
		row.MemLimitKiB, err = bytesToKiB(s)
		if err != nil {
			return row, err
		}
	}
	if s := cell(record, idx.memRSS); s != "" {
		row.MemRSSKiB, err = bytesToKiB(s)
		if err != nil {
			return row, err
		}
	}
	row.OOMCount = optionalRoundedInt(record, idx.oomCount)
	row.RestartCount = optionalRoundedInt(record, idx.restartCount)
	row.NodePressureMemory = optionalRoundedInt(record, idx.nodePressureMemory)
	row.NodePressureDisk = optionalRoundedInt(record, idx.nodePressureDisk)
	row.NodePressurePID = optionalRoundedInt(record, idx.nodePressurePID)
	row.WorkloadPodCount = optionalRoundedInt(record, idx.workloadPodCount)
	row.DesiredReplicas = optionalRoundedInt(record, idx.desiredReplicas)
	row.AvailableReplicas = optionalRoundedInt(record, idx.availableReplicas)
	return row, nil
}

func cell(record []string, i int) string {
	if i < 0 || i >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[i])
}

func optionalFloat(record []string, i int) float64 {
	s := cell(record, i)
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	return f
}

func optionalCoreToMC(record []string, i int) int64 {
	s := cell(record, i)
	if s == "" {
		return 0
	}
	v, err := coreToMillicores(s)
	if err != nil {
		return 0
	}
	return v
}

func optionalBytesToKiB(record []string, i int) int64 {
	s := cell(record, i)
	if s == "" {
		return 0
	}
	v, err := bytesToKiB(s)
	if err != nil {
		return 0
	}
	return v
}

func optionalRoundedInt(record []string, i int) int64 {
	s := cell(record, i)
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	v, ok := roundFloatToInt64(f)
	if !ok {
		return 0
	}
	return v
}

func coreToMillicores(s string) (int64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errInvalidCoreValue
	}
	if f < 0 {
		return 0, errNegativeCoreValue
	}
	v, ok := roundFloatToInt64(f * 1000)
	if !ok {
		return 0, errInvalidCoreValue
	}
	return v, nil
}

func parseInt64Field(s string) (int64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
		return 0, errInvalidByteValue
	}
	v, ok := floatToInt64(f)
	if !ok {
		return 0, errInvalidByteValue
	}
	return v, nil
}

func bytesToKiB(s string) (int64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errInvalidByteValue
	}
	if f < 0 {
		return 0, errNegativeByteValue
	}
	v, ok := roundFloatToInt64(f / 1024)
	if !ok {
		return 0, errInvalidByteValue
	}
	return v, nil
}

// roundFloatToInt64 rounds f and accepts only finite values inside int64.
// Uses >= MaxInt64 because float64(math.MaxInt64) is 2^63, which overflows int64.
func roundFloatToInt64(f float64) (int64, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	r := math.Round(f)
	if r < float64(math.MinInt64) || r >= float64(math.MaxInt64) {
		return 0, false
	}
	return int64(r), true
}

// floatToInt64 truncates toward zero and accepts only finite values inside int64.
func floatToInt64(f float64) (int64, bool) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	if f < float64(math.MinInt64) || f >= float64(math.MaxInt64) {
		return 0, false
	}
	return int64(f), true
}

func parseFlexibleTimestamp(s string) (time.Time, error) {
	for _, layout := range []string{
		"2006-01-02 15:04:05 +0000 UTC",
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05+00:00",
		"2006-01-02 15:04:05",
		time.RFC3339Nano,
		time.RFC3339,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized timestamp format: %q", s)
}
