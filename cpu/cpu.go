package cpu

import (
	"context"
	"time"
)

type MetricType int

const (
	Gauge MetricType = iota
	Counter
)

type Metric struct {
	Name      string
	Type      MetricType
	Unit      string
	Value     float64
	Labels    map[string]string
	Timestamp time.Time
}

type CPUCollector interface {
	Name() string
	Collect(ctx context.Context) ([]Metric, error)
}
