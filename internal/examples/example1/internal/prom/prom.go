package prom

import "github.com/prometheus/client_golang/prometheus"

var HTTPRequestCounter = NewHTTPRequestCounterVec(prometheus.CounterOpts{
	Namespace: "myapp",
	Subsystem: "http",
	Name:      "requests_total",
	Help:      "HTTP requests count",
})
