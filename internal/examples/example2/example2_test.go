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
	"github.com/yylego/promgen/internal/examples/example2/internal/prom"
)

var testServerURL string

func TestMain(m *testing.M) {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/login", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.WriteHeader(http.StatusOK)
		duration := time.Since(start).Seconds()
		prom.HTTPLatencyHistogram.With(&prom.HTTPLatencyHistogramParam{
			Endpoint: "/api/login", Method: r.Method,
		}).Observe(duration)
	})
	mux.HandleFunc("/api/dashboard", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		duration := time.Since(start).Seconds()
		prom.HTTPLatencyHistogram.With(&prom.HTTPLatencyHistogramParam{
			Endpoint: "/api/dashboard", Method: r.Method,
		}).Observe(duration)
	})

	mux.Handle("/metrics", promhttp.Handler())

	server := httptest.NewServer(mux)
	defer server.Close()

	testServerURL = server.URL
	m.Run()
}

func TestHistogramMetrics(t *testing.T) {
	client := restyv2.New().SetRetryCount(3).SetRetryWaitTime(time.Second)

	// Send some requests
	resp, err := client.R().Get(testServerURL + "/api/login")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	resp, err = client.R().Get(testServerURL + "/api/dashboard")
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	// Fetch and parse metrics
	fqName := prom.HTTPLatencyHistogram.FQName()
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
		tags := map[string]string{}
		for _, lp := range metric.GetLabel() {
			tags[lp.GetName()] = lp.GetValue()
		}
		t.Log("tags:", tags, "count:", metric.GetHistogram().GetSampleCount())

		if tags["endpoint"] == "/api/login" && tags["method"] == "GET" {
			require.Equal(t, uint64(1), metric.GetHistogram().GetSampleCount())
		}
		if tags["endpoint"] == "/api/dashboard" && tags["method"] == "GET" {
			require.Equal(t, uint64(1), metric.GetHistogram().GetSampleCount())
			require.Greater(t, metric.GetHistogram().GetSampleSum(), 0.0)
		}
	}
}
