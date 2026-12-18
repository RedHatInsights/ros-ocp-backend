package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/go-playground/validator/v10"
	"golang.org/x/sync/errgroup"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/ingestion"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/logging"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/plugin"
	_ "github.com/redhatinsights/ros-ocp-backend/robne/internal/plugins"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/types"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/utils"
)

var (
	readCSVBody        = utils.ReadCSVBodyFromUrl
	csvDispatchHandled atomic.Int64 // test counters
	csvFallbackCalls   atomic.Int64
)

func resetIngestCounters() {
	csvDispatchHandled.Store(0)
	csvFallbackCalls.Store(0)
}

// ProcessReport streams container/namespace CSVs from one upload message.
// Other file types are skipped. T2: parse only.
func ProcessReport(ctx context.Context, msg types.KafkaMsg) error {
	if err := validator.New().Struct(msg); err != nil {
		return err
	}
	return parallelIngestFiles(ctx, msg)
}

func parallelIngestFiles(ctx context.Context, msg types.KafkaMsg) error {
	if len(msg.Files) == 0 {
		return nil
	}
	if len(msg.Files) == 1 {
		return processOneFile(ctx, msg, msg.Files[0])
	}

	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(manifestDownloadWorkers())
	for _, file := range msg.Files {
		file := file
		eg.Go(func() error { return processOneFile(egCtx, msg, file) })
	}
	return eg.Wait()
}

func processOneFile(ctx context.Context, msg types.KafkaMsg, file string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch utils.DetermineCSVType(file) {
	case types.PayloadTypeContainer:
		return ingestFile(ctx, file, msg, "container", ingestion.StreamParseContainerCSV)
	case types.PayloadTypeNamespace:
		return ingestFile(ctx, file, msg, "namespace", ingestion.StreamParseNamespaceCSV)
	default:
		logging.ForOrg(msg.Metadata.Org_id, msg.Metadata.Cluster_uuid).
			Infof("skipping non container/namespace CSV %s", file)
		return nil
	}
}

func ingestFile(
	ctx context.Context,
	fileURL string,
	msg types.KafkaMsg,
	csvType string,
	parse func(context.Context, io.Reader, string, string) (int, error),
) error {
	orgID := msg.Metadata.Org_id
	clusterUUID := msg.Metadata.Cluster_uuid

	body, err := readCSVBody(fileURL)
	if err != nil {
		return fmt.Errorf("fetch %s CSV: %w", csvType, err)
	}
	defer func() { _ = body.Close() }()

	handled, err := plugin.DispatchCSV(ctx, body, orgID, clusterUUID, csvType)
	if err != nil {
		return fmt.Errorf("%s CSV plugin: %w", csvType, err)
	}
	if handled {
		csvDispatchHandled.Add(1)
		return nil
	}

	csvFallbackCalls.Add(1)
	_, err = parse(ctx, body, orgID, clusterUUID)
	if err != nil {
		return fmt.Errorf("%s CSV stream: %w", csvType, err)
	}
	return nil
}

func manifestDownloadWorkers() int {
	raw := os.Getenv("ROS_MANIFEST_DOWNLOAD_WORKERS")
	if raw == "" {
		return 2
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 2
	}
	return n
}
