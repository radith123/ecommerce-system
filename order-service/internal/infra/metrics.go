package infra

import "github.com/prometheus/client_golang/prometheus"

var (
    HttpRequests = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"endpoint", "status"},
    )

    HttpDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "Request duration",
        },
        []string{"endpoint"},
    )
)

func InitMetrics() {
    prometheus.MustRegister(HttpRequests, HttpDuration)
}