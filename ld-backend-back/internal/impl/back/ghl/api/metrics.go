package ldghlapi

import "github.com/prometheus/client_golang/prometheus"

var ghlRequestTimeMs = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "ld_ghl_request_time_ms",
		Help:    "GHL request time in milliseconds",
		Buckets: []float64{100, 500, 1000, 5000},
	},
	[]string{"method", "status_code"},
)

func init() {
	// 2. Register metrics with Prometheus's default registry
	prometheus.MustRegister(ghlRequestTimeMs)
}
