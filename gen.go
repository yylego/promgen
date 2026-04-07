package promgen

// GenGaugeCode generates type-safe Go source code wrapping prometheus.GaugeVec.
//
// GenGaugeCode 生成包装 prometheus.GaugeVec 的类型安全 Go 源代码。
func (item *MetricItem) GenGaugeCode() string {
	return item.Fields.gen(item.ClassName, item.ParamName, "GaugeVec", "GaugeOpts", "NewGaugeVec", "With", "prometheus.Gauge")
}

// GenCounterCode generates type-safe Go source code wrapping prometheus.CounterVec.
//
// GenCounterCode 生成包装 prometheus.CounterVec 的类型安全 Go 源代码。
func (item *MetricItem) GenCounterCode() string {
	return item.Fields.gen(item.ClassName, item.ParamName, "CounterVec", "CounterOpts", "NewCounterVec", "With", "prometheus.Counter")
}

// GenHistogramCode generates type-safe Go source code wrapping prometheus.HistogramVec.
//
// GenHistogramCode 生成包装 prometheus.HistogramVec 的类型安全 Go 源代码。
func (item *MetricItem) GenHistogramCode() string {
	return item.Fields.gen(item.ClassName, item.ParamName, "HistogramVec", "HistogramOpts", "NewHistogramVec", "With", "prometheus.Observer")
}

// GenSummaryCode generates type-safe Go source code wrapping prometheus.SummaryVec.
//
// GenSummaryCode 生成包装 prometheus.SummaryVec 的类型安全 Go 源代码。
func (item *MetricItem) GenSummaryCode() string {
	return item.Fields.gen(item.ClassName, item.ParamName, "SummaryVec", "SummaryOpts", "NewSummaryVec", "With", "prometheus.Observer")
}
