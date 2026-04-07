package promgen

import (
	"os"

	"github.com/yylego/formatgo"
	"github.com/yylego/must"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/printgo"
	"github.com/yylego/rese"
	"github.com/yylego/syntaxgo/syntaxgo_ast"
	"github.com/yylego/zaplog"
)

// VecType represents the Prometheus metric vec type.
//
// VecType 表示 Prometheus 指标向量的类型。
type VecType string

const (
	GAUGE     VecType = "GAUGE"     // prometheus.GaugeVec
	COUNTER   VecType = "COUNTER"   // prometheus.CounterVec
	HISTOGRAM VecType = "HISTOGRAM" // prometheus.HistogramVec
	SUMMARY   VecType = "SUMMARY"   // prometheus.SummaryVec
)

// MetricItem defines the data of one metric vec to generate.
// Fields is the tag definitions.
// ClassName is the generated vec struct name (e.g. "HTTPRequestCounterVec").
// ParamName is the generated param struct name (e.g. "HTTPRequestCounterParam").
//
// MetricItem 定义一个要生成的指标向量的数据。
// Fields 是标签字段定义。
// ClassName 是生成的 vec 包装结构体名（如 "HTTPRequestCounterVec"）。
// ParamName 是生成的 param 结构体名（如 "HTTPRequestCounterParam"）。
type MetricItem struct {
	Fields    MetricFields
	ClassName string
	ParamName string
}

// MetricType combines a MetricItem with a VecType to produce generated code.
// Item is the metric data definition.
// Type is the Prometheus metric type (GAUGE, COUNTER, HISTOGRAM, SUMMARY).
//
// MetricType 将 MetricItem 与 VecType 组合以生成代码。
// Item 是指标数据定义。
// Type 是 Prometheus 指标类型（GAUGE、COUNTER、HISTOGRAM、SUMMARY）。
type MetricType struct {
	Item *MetricItem
	Type VecType
}

// Gen generates the type-safe vec code string based on the metric type.
//
// Gen 根据指标类型生成类型安全的 vec 代码字符串。
func (m *MetricType) Gen() string {
	switch m.Type {
	case GAUGE:
		return m.Item.GenGaugeCode()
	case COUNTER:
		return m.Item.GenCounterCode()
	case HISTOGRAM:
		return m.Item.GenHistogramCode()
	case SUMMARY:
		return m.Item.GenSummaryCode()
	default:
		return m.Item.GenGaugeCode()
	}
}

// Gen generates type-safe vec code and writes the output to the given path.
// outputPath is the absolute path to the target .go file (e.g. "/path/to/prom/prom.gen.go").
// The package name is auto-detected from existing .go files in the same path using syntaxgo.
//
// Gen 为所有配置项生成类型安全的 vec 代码并写入输出文件。
// outputPath 是目标 .go 文件的绝对路径（如 "/path/to/prom/prom.gen.go"）。
// 包名通过 syntaxgo 自动从同目录下已有的 .go 文件中检测。
func Gen(outputPath string, items ...*MetricType) error {
	if !osmustexist.IsFile(outputPath) {
		zaplog.SUG.Panic("output file not exist, please create it first: ", outputPath)
	}
	pkgName := must.Nice(syntaxgo_ast.GetPackageNameFromPath(outputPath))

	ptx := printgo.NewPTX()
	ptx.Println("package " + pkgName)
	ptx.Println()
	for _, item := range items {
		ptx.Print(item.Gen())
		ptx.Println()
	}

	formatted := rese.A1(formatgo.FormatBytes(ptx.Bytes()))
	return os.WriteFile(outputPath, formatted, 0644)
}
