// Package types holds the Kafka upload message and the CSV payload kinds
// this ROBNE port ingests. Other report kinds are not represented; callers
// treat anything else as unknown and skip it.
package types

type PayloadType string

const (
	PayloadTypeContainer PayloadType = "container"
	PayloadTypeNamespace PayloadType = "namespace"
	PayloadTypeUnknown   PayloadType = "unknown"
)

// KafkaMsg is the upload-topic message. Type is not a field: each file URL
// is classified by filename.
type KafkaMsg struct {
	Request_id   string `validate:"required"`
	B64_identity string `validate:"required"`
	Metadata     struct {
		Account       string
		Org_id        string `validate:"required"`
		Source_id     string `validate:"required"`
		Cluster_uuid  string `validate:"required,uuid"`
		Cluster_alias string `validate:"required"`
	} `validate:"required"`
	Files []string `validate:"required,min=1,max=1000,dive,required,url"`
}
