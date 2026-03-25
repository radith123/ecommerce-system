package middleware

import (
    "context"
    "net/http"
    // "strconv"
    "time"

    "github.com/redis/go-redis/v9"
)

func RateLimitMiddleware(rdb *redis.Client, limit int) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ctx := context.Background()

            userID := r.Header.Get("X-User-ID") // nanti dari JWT

            key := "rate:" + userID

            count, _ := rdb.Incr(ctx, key).Result()

            if count == 1 {
                rdb.Expire(ctx, key, time.Second)
            }

            if count > int64(limit) {
                http.Error(w, "too many requests", http.StatusTooManyRequests)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}