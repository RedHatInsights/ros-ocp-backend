package plugin

import (
	"context"
	"io"
)

// FindCSVIngestor returns the first enabled CSVIngestor that claims csvType.
func FindCSVIngestor(csvType string) CSVIngestor {
	for _, ing := range ByTrait[CSVIngestor]() {
		for _, ct := range ing.SupportedCSVTypes() {
			if ct == csvType {
				return ing
			}
		}
	}
	return nil
}

// DispatchCSV runs the enabled CSVIngestor for csvType.
// handled=false leaves the reader unread for the caller fallback.
func DispatchCSV(ctx context.Context, r io.Reader, orgID, clusterUUID, csvType string) (handled bool, err error) {
	ing := FindCSVIngestor(csvType)
	if ing == nil {
		return false, nil
	}
	return true, ing.IngestCSV(ctx, r, orgID, clusterUUID)
}
