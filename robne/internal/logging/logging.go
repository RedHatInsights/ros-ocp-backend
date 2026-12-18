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
