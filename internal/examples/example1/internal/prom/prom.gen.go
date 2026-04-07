package prom

import "github.com/prometheus/client_golang/prometheus"

type HTTPRequestCounterParam struct {
	Endpoint   string //endpoint
	Method     string //method
	StatusCode string //status_code
}

func (param *HTTPRequestCounterParam) Labels() map[string]string {
	return map[string]string{"endpoint": param.Endpoint, "method": param.Method, "status_code": param.StatusCode}
}

type HTTPRequestCounterVec struct {
	metric *prometheus.CounterVec
	fqName string
}

func NewHTTPRequestCounterVec(opts prometheus.CounterOpts) *HTTPRequestCounterVec {
	metric := prometheus.NewCounterVec(opts, []string{"endpoint", "method", "status_code"})
	prometheus.MustRegister(metric)
	return &HTTPRequestCounterVec{metric: metric, fqName: prometheus.BuildFQName(opts.Namespace, opts.Subsystem, opts.Name)}
}

func (T *HTTPRequestCounterVec) FQName() string {
	return T.fqName
}

func (T *HTTPRequestCounterVec) With(param *HTTPRequestCounterParam) prometheus.Counter {
	return T.metric.WithLabelValues(param.Endpoint, param.Method, param.StatusCode)
}
