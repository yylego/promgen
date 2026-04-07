package promgen

import (
	"fmt"
	"strings"

	"github.com/yylego/printgo"
)

// MetricField defines a mapping between a Go struct field and a Prometheus metric tag.
// FieldName is the Go struct field name (e.g. "PartName").
// MetricTag is the Prometheus metric tag name (e.g. "pc_performance").
//
// MetricField 定义 Go 结构体字段与 Prometheus 指标标签之间的映射。
// FieldName 是 Go 结构体字段名（如 "PartName"）。
// MetricTag 是 Prometheus 指标标签名（如 "pc_performance"）。
type MetricField struct {
	FieldName string
	MetricTag string
}

// MetricFields is a slice of MetricField pointers, providing batch code generation methods.
//
// MetricFields 是 MetricField 指针的切片，提供批量代码生成方法。
type MetricFields []*MetricField

// metricTagsQuoted returns all MetricTag values wrapped in double quotes.
//
// metricTagsQuoted 返回所有 MetricTag 值的双引号包裹形式。
func (vfs MetricFields) metricTagsQuoted() []string {
	quoted := make([]string, 0, len(vfs))
	for _, vf := range vfs {
		quoted = append(quoted, `"`+vf.MetricTag+`"`)
	}
	return quoted
}

// prefixFieldNames returns all FieldName values with the given prefix prepended.
//
// prefixFieldNames 返回所有 FieldName 值加上指定前缀后的结果。
func (vfs MetricFields) prefixFieldNames(prefix string) []string {
	names := make([]string, 0, len(vfs))
	for _, vf := range vfs {
		names = append(names, prefix+vf.FieldName)
	}
	return names
}

// genParamStruct generates the param struct definition and its Labels() method.
//
// genParamStruct 生成参数结构体定义及其 Labels() 方法。
func (vfs MetricFields) genParamStruct(paramName string) string {
	ptx := printgo.NewPTX()
	ptx.Println("type " + paramName + " struct{")
	for _, vf := range vfs {
		ptx.Println(fmt.Sprintf("\t%s string //%s", vf.FieldName, vf.MetricTag))
	}
	ptx.Println("}")
	ptx.Println()

	pairs := make([]string, 0, len(vfs))
	for _, vf := range vfs {
		pairs = append(pairs, `"`+vf.MetricTag+`": param.`+vf.FieldName)
	}
	ptx.Println(`func (param *` + paramName + `) Labels() map[string]string {`)
	ptx.Println(`	return map[string]string{` + strings.Join(pairs, ", ") + `}`)
	ptx.Println(`}`)
	return ptx.String()
}

// gen is the common generation logic used in all Gen*Code methods.
// vecTypeName is the Prometheus vec type (e.g. "GaugeVec", "CounterVec").
// optsTypeName is the Prometheus opts type (e.g. "GaugeOpts", "CounterOpts").
// newVecFunc is the Prometheus NewXxx function name (e.g. "NewGaugeVec", "NewCounterVec").
// accessName is the access method name (e.g. "With").
// accessReturnType is the return type (e.g. "prometheus.Gauge", "prometheus.Observer").
func (vfs MetricFields) gen(className, paramName, vecTypeName, optsTypeName, newVecFunc, accessName, accessReturnType string) string {
	ptx := printgo.NewPTX()
	ptx.Print(vfs.genParamStruct(paramName))
	ptx.Println()
	ptx.Println(`type ` + className + ` struct {`)
	ptx.Println(`	metric *prometheus.` + vecTypeName)
	ptx.Println(`	fqName string`)
	ptx.Println(`}`)
	ptx.Println()
	ptx.Println(`func New` + className + `(opts prometheus.` + optsTypeName + `) *` + className + ` {`)
	ptx.Println(`	metric := prometheus.` + newVecFunc + `(opts, []string{` + strings.Join(vfs.metricTagsQuoted(), ", ") + `})`)
	ptx.Println(`	prometheus.MustRegister(metric)`)
	ptx.Println(`	return &` + className + `{metric: metric, fqName: prometheus.BuildFQName(opts.Namespace, opts.Subsystem, opts.Name)}`)
	ptx.Println(`}`)
	ptx.Println()
	ptx.Println(`func (T *` + className + `) FQName() string {`)
	ptx.Println(`	return T.fqName`)
	ptx.Println(`}`)
	ptx.Println()
	ptx.Println(`func (T *` + className + `) ` + accessName + `(param *` + paramName + `) ` + accessReturnType + ` {`)
	ptx.Println(`	return T.metric.WithLabelValues(` + strings.Join(vfs.prefixFieldNames("param."), ", ") + `)`)
	ptx.Println(`}`)
	return ptx.String()
}
