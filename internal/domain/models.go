package domain

import (
	"time"
)

// Data represents the core entity that is fetched from REST API.
type Data struct {
	// ID is a unique identifier for this data snapshot.
	ID string
	// Endpoint is the name of the endpoint this data was fetched from.
	Endpoint string
	// Content contains the actual data payload from the API.
	Content map[string]interface{}
	// LastUpdated is the timestamp of the last modification.
	LastUpdated time.Time
}

// ChangeEvent represents an event when data changes are detected.
type ChangeEvent struct {
	// EventID is a unique identifier for this change event.
	EventID string
	// Endpoint is the name of the endpoint where the change occurred.
	Endpoint string
	// StoragePath is the location where the data is stored.
	StoragePath string
	// ChangeType indicates the type of change: "created", "updated", or "deleted".
	ChangeType string
	// LastUpdated is the timestamp of the last modification.
	LastUpdated time.Time
	// PreviousData contains the old data (nil for new data).
	PreviousData *Data
	// CurrentData contains the new data.
	CurrentData *Data
}

// EndpointConfig represents configuration for a REST endpoint to monitor.
type EndpointConfig struct {
	// Name is the unique identifier for this endpoint.
	Name string `yaml:"name"`
	// URL is the REST endpoint to fetch the data from
	URL string `yaml:"url"`
	// Method is the REST method to use
	Method string `yaml:"method"`
	// PollIntervalSec is how often to we would like to poll this endpoint.
	PollIntervalSec int `yaml:"poll_interval_sec"`
}
