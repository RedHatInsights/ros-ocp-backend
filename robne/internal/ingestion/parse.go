package ingestion

import (
	"context"
	"io"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/logging"
	libcsv "github.com/redhatinsights/ros-ocp-backend/robne/librobne/csv"
)

// StreamParseContainerCSV streams a container ROS CSV one row at a time.
// No full-file buffer. No digest writes (T3).
func StreamParseContainerCSV(ctx context.Context, r io.Reader, orgID, clusterUUID string) (int, error) {
	count := 0
	skipped, err := libcsv.ForEachRow(ctx, r, func(libcsv.Row) error {
		count++
		return nil
	})
	if err != nil {
		return count, err
	}
	logParseResult(orgID, clusterUUID, "container", count, skipped)
	return count, nil
}

// StreamParseNamespaceCSV streams a namespace ROS CSV one row at a time.
// No full-file buffer. No digest writes (T3).
func StreamParseNamespaceCSV(ctx context.Context, r io.Reader, orgID, clusterUUID string) (int, error) {
	count := 0
	skipped, err := libcsv.ForEachNamespace(ctx, r, func(libcsv.NamespaceRow) error {
		count++
		return nil
	})
	if err != nil {
		return count, err
	}
	logParseResult(orgID, clusterUUID, "namespace", count, skipped)
	return count, nil
}

func logParseResult(orgID, clusterUUID, kind string, count, skipped int) {
	log := logging.ForOrg(orgID, clusterUUID)
	if skipped > 0 {
		log.Warnf("stream %s CSV: skipped %d malformed rows", kind, skipped)
	}
	if count == 0 {
		log.Infof("stream %s CSV: no rows parsed", kind)
		return
	}
	log.Infof("stream %s CSV: %d rows", kind, count)
}
