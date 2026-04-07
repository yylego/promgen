package main_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	restyv2 "github.com/go-resty/resty/v2"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/require"
	"github.com/yylego/promgen/internal/examples/example1/internal/prom"
)

var testServerURL string

func TestMain(m *testing.M) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		prom.HTTPRequestCounter.With(&prom.HTTPRequestCounterParam{
			Endpoint: "/api/login", Method: r.Method, StatusCode: "200",
		}).Inc()
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/api/dashboard", func(w http.ResponseWriter, r *http.Request) {
		prom.HTTPRequestCounter.With(&prom.HTTPRequestCounterParam{
			Endpoint: "/api/dashboard", Method: r.Method, StatusCode: "200",
		}).Inc()
		w.WriteHeader(http.StatusOK)
	})

	mux.Handle("/metrics", promhttp.Handler())

	server := httptest.NewServer(mux)
	defer server.Close()

	testServerURL = server.URL
	m.Run()
}

func TestCounterMetrics(t *testing.T) {
	client := restyv2.New().SetRetryCount(3).SetRetryWaitTime(time.Second)

	// Send some requests
	resp, err := client.R().Get(testServerURL + "/api/login")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	resp, err = client.R().Get(testServerURL + "/api/login")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	resp, err = client.R().Post(testServerURL + "/api/dashboard")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	// Fetch and parse metrics
	fqName := prom.HTTPRequestCounter.FQName()
	t.Log("fqName:", fqName)

	resp, err = client.R().Get(testServerURL + "/metrics")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	// Parse metrics output using expfmt
	tp := expfmt.NewTextParser(model.LegacyValidation)
	families, err := tp.TextToMetricFamilies(strings.NewReader(resp.String() + "\n"))
	require.NoError(t, err)

	// Find the metric group by fqName
	mf, ok := families[fqName]
	require.True(t, ok, "metric %s not found", fqName)
	t.Log("metric:", mf.GetName(), "type:", mf.GetType())

	// Check metrics exist with expected tags
	require.NotEmpty(t, mf.GetMetric())
	for _, metric := range mf.GetMetric() {
		t.Log("tags:", metric.GetLabel(), "value:", metric.GetCounter().GetValue())
	}

	// Check specific tag combinations exist
	found := false
	for _, metric := range mf.GetMetric() {
		tags := map[string]string{}
		for _, lp := range metric.GetLabel() {
			tags[lp.GetName()] = lp.GetValue()
		}
		if tags["endpoint"] == "/api/login" && tags["method"] == "GET" && tags["status_code"] == "200" {
			require.Equal(t, float64(2), metric.GetCounter().GetValue())
			found = true
		}
	}
	require.True(t, found, "expected metric with endpoint=/api/login method=GET not found")
}
