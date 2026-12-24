// Package logging is a small ROBNE logger that does not pull the root
// service config (Clowder / CloudWatch).
package logging

import "github.com/sirupsen/logrus"

var base = logrus.New()

func init() {
	base.SetFormatter(&logrus.JSONFormatter{})
	base.SetLevel(logrus.InfoLevel)
}

// GetLogger returns a log entry for the ROBNE ingest path.
func GetLogger() *logrus.Entry {
	return logrus.NewEntry(base)
}

// ForOrg returns a logger tagged with the org and cluster being ingested.
func ForOrg(orgID, clusterUUID string) *logrus.Entry {
	return GetLogger().WithFields(logrus.Fields{
		"org_id":       orgID,
		"cluster_uuid": clusterUUID,
	})
}

// ForCSV returns a logger tagged with org, cluster, CSV kind, and a safe file
// label (host/basename — no query string or userinfo). Empty csvType/csvFile
// are omitted from the fields.
func ForCSV(orgID, clusterUUID, csvType, csvFile string) *logrus.Entry {
	fields := logrus.Fields{
		"org_id":       orgID,
		"cluster_uuid": clusterUUID,
	}
	if csvType != "" {
		fields["csv_type"] = csvType
	}
	if csvFile != "" {
		fields["csv_file"] = csvFile
	}
	return GetLogger().WithFields(fields)
}
