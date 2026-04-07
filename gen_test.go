package promgen

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/formatgo"
	"github.com/yylego/rese"
)

func TestMetricItem_GenGaugeCode(t *testing.T) {
	item := &MetricItem{
		Fields:    MetricFields{{FieldName: "PartName", MetricTag: "pc_performance"}},
		ClassName: "GaugeVec1x",
		ParamName: "GaugeParam1xType",
	}
	code := item.GenGaugeCode()
	t.Log(code)
	require.Contains(t, code, "type GaugeParam1xType struct")
	require.Contains(t, code, "type GaugeVec1x struct")
	require.Contains(t, code, "func NewGaugeVec1x")
	require.Contains(t, code, "func (T *GaugeVec1x) With")
	require.Contains(t, code, `"pc_performance"`)
	require.Contains(t, code, "param.PartName")

	data := rese.A1(formatgo.FormatBytes([]byte("package example\n\nimport \"github.com/prometheus/client_golang/prometheus\"\n\n" + code)))
	t.Log(string(data))
}

func TestMetricItem_GenGaugeCode_MultiLabels(t *testing.T) {
	item := &MetricItem{
		Fields: MetricFields{
			{FieldName: "Part", MetricTag: "pc_part"},
			{FieldName: "Name", MetricTag: "perf_tag"},
		},
		ClassName: "GaugeVec2x",
		ParamName: "GaugeParam2xType",
	}
	code := item.GenGaugeCode()
	t.Log(code)
	require.Contains(t, code, `"pc_part", "perf_tag"`)
	require.Contains(t, code, "param.Part, param.Name")

	data := rese.A1(formatgo.FormatBytes([]byte("package example\n\nimport \"github.com/prometheus/client_golang/prometheus\"\n\n" + code)))
	t.Log(string(data))
}

func TestMetricItem_GenCounterCode(t *testing.T) {
	item := &MetricItem{
		Fields: MetricFields{
			{FieldName: "A", MetricTag: "va"},
			{FieldName: "B", MetricTag: "vb"},
			{FieldName: "C", MetricTag: "vc"},
		},
		ClassName: "CounterVec3x",
		ParamName: "CounterParam3xType",
	}
	code := item.GenCounterCode()
	t.Log(code)
	require.Contains(t, code, "type CounterParam3xType struct")
	require.Contains(t, code, "type CounterVec3x struct")
	require.Contains(t, code, "prometheus.CounterVec")
	require.Contains(t, code, "func NewCounterVec3x")
	require.Contains(t, code, "func (T *CounterVec3x) With")
	require.Contains(t, code, `"va", "vb", "vc"`)
	require.Contains(t, code, "param.A, param.B, param.C")

	data := rese.A1(formatgo.FormatBytes([]byte("package example\n\nimport \"github.com/prometheus/client_golang/prometheus\"\n\n" + code)))
	t.Log(string(data))
}

func TestMetricItem_GenHistogramCode(t *testing.T) {
	item := &MetricItem{
		Fields: MetricFields{
			{FieldName: "A", MetricTag: "va"},
			{FieldName: "B", MetricTag: "vb"},
			{FieldName: "C", MetricTag: "vc"},
			{FieldName: "D", MetricTag: "vd"},
		},
		ClassName: "HistogramVec4x",
		ParamName: "HistogramParam4xType",
	}
	code := item.GenHistogramCode()
	t.Log(code)
	require.Contains(t, code, "type HistogramParam4xType struct")
	require.Contains(t, code, "prometheus.HistogramVec")
	require.Contains(t, code, "func NewHistogramVec4x")
	require.Contains(t, code, "func (T *HistogramVec4x) With")
	require.Contains(t, code, `"va", "vb", "vc", "vd"`)

	data := rese.A1(formatgo.FormatBytes([]byte("package example\n\nimport \"github.com/prometheus/client_golang/prometheus\"\n\n" + code)))
	t.Log(string(data))
}

func TestMetricItem_GenSummaryCode(t *testing.T) {
	item := &MetricItem{
		Fields: MetricFields{
			{FieldName: "A", MetricTag: "va"},
			{FieldName: "B", MetricTag: "vb"},
		},
		ClassName: "SummaryVec2x",
		ParamName: "SummaryParam2xType",
	}
	code := item.GenSummaryCode()
	t.Log(code)
	require.Contains(t, code, "type SummaryParam2xType struct")
	require.Contains(t, code, "prometheus.SummaryVec")
	require.Contains(t, code, "func NewSummaryVec2x")
	require.Contains(t, code, "func (T *SummaryVec2x) With")
	require.Contains(t, code, `"va", "vb"`)

	data := rese.A1(formatgo.FormatBytes([]byte("package example\n\nimport \"github.com/prometheus/client_golang/prometheus\"\n\n" + code)))
	t.Log(string(data))
}
