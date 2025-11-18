package probe

import (
	"context"
	"time"
)

type Target struct {
	URL     string
	Timeout time.Duration
	Match   string
}

type Result struct {
	TS      time.Time // Timestamp of the probe
	URL     string    // Target URL
	OK      bool      // Whether the probe was successful
	Status  int       // HTTP status code
	Latency int64     // Time taken for the probe
	Matched bool      // Whether the response matched the expected content
	Error   string    // Error message if the probe failed
	Down    bool      // Deprecated: use !OK instead
}

type Probe interface {
	Run(ctx context.Context, target Target) (Result, error)
}

type HTTPProbe struct{}
