// Command stream-happy-path streams sample container and namespace CSVs
// through the ROBNE T2 parsers (no Kafka, no DB).
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/redhatinsights/ros-ocp-backend/robne/internal/ingestion"
)

func main() {
	containerPath := flag.String("container", "robne/testdata/ros-openshift-container-sample.csv", "container ROS CSV path")
	namespacePath := flag.String("namespace", "robne/testdata/ros-openshift-namespace-sample.csv", "namespace ROS CSV path")
	orgID := flag.String("org", "happy-path-org", "org id for log context")
	clusterUUID := flag.String("cluster", "11111111-1111-1111-1111-111111111111", "cluster uuid for log context")
	flag.Parse()

	ctx := context.Background()

	containerRows, err := streamFile(ctx, *containerPath, *orgID, *clusterUUID, ingestion.StreamParseContainerCSV)
	if err != nil {
		fmt.Fprintf(os.Stderr, "container stream failed: %v\n", err)
		os.Exit(1)
	}
	namespaceRows, err := streamFile(ctx, *namespacePath, *orgID, *clusterUUID, ingestion.StreamParseNamespaceCSV)
	if err != nil {
		fmt.Fprintf(os.Stderr, "namespace stream failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("happy-path ok: container_rows=%d namespace_rows=%d\n", containerRows, namespaceRows)
}

func streamFile(
	ctx context.Context,
	path, orgID, clusterUUID string,
	parse func(context.Context, io.Reader, string, string) (int, error),
) (int, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()
	return parse(ctx, f, orgID, clusterUUID)
}
