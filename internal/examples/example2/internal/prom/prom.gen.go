package prom

import "github.com/prometheus/client_golang/prometheus"

type HTTPLatencyHistogramParam struct {
	Endpoint string //endpoint
	Method   string //method
}

func (param *HTTPLatencyHistogramParam) Labels() map[string]string {
	return map[string]string{"endpoint": param.Endpoint, "method": param.Method}
}

type HTTPLatencyHistogramVec struct {
	metric *prometheus.HistogramVec
	fqName string
}

func NewHTTPLatencyHistogramVec(opts prometheus.HistogramOpts) *HTTPLatencyHistogramVec {
	metric := prometheus.NewHistogramVec(opts, []string{"endpoint", "method"})
	prometheus.MustRegister(metric)
	return &HTTPLatencyHistogramVec{metric: metric, fqName: prometheus.BuildFQName(opts.Namespace, opts.Subsystem, opts.Name)}
}

func (T *HTTPLatencyHistogramVec) FQName() string {
	return T.fqName
}

func (T *HTTPLatencyHistogramVec) With(param *HTTPLatencyHistogramParam) prometheus.Observer {
	return T.metric.WithLabelValues(param.Endpoint, param.Method)
}
