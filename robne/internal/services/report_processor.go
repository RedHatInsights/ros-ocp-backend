package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/go-playground/validator/v10"

	_ "github.com/redhatinsights/ros-ocp-backend/robne/internal/core-plugins"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/ingestion"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/logging"
	"github.com/redhatinsights/ros-ocp-backend/robne/internal/plugin"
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
//
// File URLs are fetched via utils.ReadCSVBodyFromUrl. Set ROS_CSV_ALLOWED_HOSTS
// (and ROS_CSV_ALLOW_HTTP=true for plaintext lab URLs) before running against
// real or httptest URLs; see robne/README.md.
//
// One file failure does not cancel the others; all eligible files are attempted
// and errors are joined.
func ProcessReport(ctx context.Context, msg types.KafkaMsg) error {
	if err := validator.New().Struct(msg); err != nil {
		return err
	}
	if len(msg.Files) == 1 {
		return processFilePerWorker(ctx, msg, msg.Files[0])
	}

	workers := manifestDownloadWorkers()
	sem := make(chan struct{}, workers)
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		errs []error
	)
	for _, file := range msg.Files {
		file := file
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := processFilePerWorker(ctx, msg, file); err != nil {
				mu.Lock()
				errs = append(errs, err)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(errs) == 0 {
		return nil
	}
	// errors.Join keeps each file's cause unwrap-able; outer text names how many failed.
	return fmt.Errorf("report ingest: %d of %d file(s) failed: %w", len(errs), len(msg.Files), errors.Join(errs...))
}

func processFilePerWorker(ctx context.Context, msg types.KafkaMsg, file string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch utils.DetermineCSVType(file) {
	case types.PayloadTypeContainer:
		return ingestFile(ctx, file, msg, "container", ingestion.StreamParseContainerCSV)
	case types.PayloadTypeNamespace:
		return ingestFile(ctx, file, msg, "namespace", ingestion.StreamParseNamespaceCSV)
	default:
		logging.ForCSV(msg.Metadata.Org_id, msg.Metadata.Cluster_uuid, "", utils.SafeCSVURLForLog(file)).
			Infof("skipping non container/namespace CSV")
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
	safeURL := utils.SafeCSVURLForLog(fileURL)

	body, err := readCSVBody(ctx, fileURL)
	if err != nil {
		return fmt.Errorf("%s CSV %s: fetch failed: %w", csvType, safeURL, err)
	}
	defer func() { _ = body.Close() }()

	handled, err := plugin.DispatchCSV(ctx, body, orgID, clusterUUID, csvType)
	if err != nil {
		return fmt.Errorf("%s CSV %s: plugin failed: %w", csvType, safeURL, err)
	}
	if handled {
		csvDispatchHandled.Add(1)
		logging.ForCSV(orgID, clusterUUID, csvType, safeURL).Infof("CSV ingested via plugin")
		return nil
	}

	csvFallbackCalls.Add(1)
	_, err = parse(ctx, body, orgID, clusterUUID)
	if err != nil {
		return fmt.Errorf("%s CSV %s: stream parse failed: %w", csvType, safeURL, err)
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
