package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// http requests
	HttpRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HttpDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// CI/CD platform
	// TODO: Add API Version label
	CicdRuns = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cicd_runs_total",
			Help: "Total number of pipeline runs",
		},
		[]string{"repository", "name", "status", "api_version"},
	)

	CicdDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cicd_build_duration_seconds",
			Help:    "Build duration in seconds of successful runs",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"repository", "name", "api_version"},
	)
)
