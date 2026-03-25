package handler

import (
	"net/http"

	"github.com/redis/go-redis/v9"
	"github.com/username/ecommerce-system/order-service/internal/middleware"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func (h *Handler) Routes(rdb *redis.Client) http.Handler {
    mux := http.NewServeMux()

    mux.Handle("/api/v1/orders", middleware.AuthMiddleware(http.HandlerFunc(h.CreateOrder)))

	mux.Handle("/metrics", promhttp.Handler())

    return middleware.RateLimitMiddleware(rdb, 5)(mux)
}