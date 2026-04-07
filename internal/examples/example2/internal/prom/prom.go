package prom

import "github.com/prometheus/client_golang/prometheus"

var HTTPLatencyHistogram = NewHTTPLatencyHistogramVec(prometheus.HistogramOpts{
	Namespace: "myapp",
	Subsystem: "http",
	Name:      "request_duration_seconds",
	Help:      "HTTP request duration in seconds",
	Buckets:   prometheus.DefBuckets,
})
