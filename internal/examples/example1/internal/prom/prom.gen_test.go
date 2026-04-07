package prom

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/osexistpath/osmustexist"
	"github.com/yylego/promgen"
	"github.com/yylego/runpath/runtestpath"
)

func TestGenerate(t *testing.T) {
	absPath := osmustexist.FILE(runtestpath.SrcPath(t))
	t.Log(absPath)

	require.NoError(t, promgen.Gen(absPath,
		&promgen.MetricType{
			Item: &promgen.MetricItem{
				Fields: promgen.MetricFields{
					{FieldName: "Endpoint", MetricTag: "endpoint"},
					{FieldName: "Method", MetricTag: "method"},
					{FieldName: "StatusCode", MetricTag: "status_code"},
				},
				ClassName: "HTTPRequestCounterVec",
				ParamName: "HTTPRequestCounterParam",
			},
			Type: promgen.COUNTER,
		},
	))
}
