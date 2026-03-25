package middleware

import (
    "net/http"
    "time"

    "github.com/username/ecommerce-system/order-service/internal/infra"
)

func MetricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        rw := &responseWriter{ResponseWriter: w, status: 200}

        next.ServeHTTP(rw, r)

        duration := time.Since(start).Seconds()

        infra.HttpRequests.WithLabelValues(r.URL.Path, http.StatusText(rw.status)).Inc()
        infra.HttpDuration.WithLabelValues(r.URL.Path).Observe(duration)
    })
}

type responseWriter struct {
    http.ResponseWriter
    status int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.status = code
    rw.ResponseWriter.WriteHeader(code)
}