package middleware

import (
    "os"
    "context"
    "net/http"
    "strings"

    "github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")

        if authHeader == "" {
            http.Error(w, "missing token", http.StatusUnauthorized)
            return
        }

        if !strings.HasPrefix(authHeader, "Bearer ") {
            http.Error(w, "invalid token format", http.StatusUnauthorized)
            return
        }

        // tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

        // token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        //     return jwtKey, nil
        // })

        // if err != nil || !token.Valid {
        //     http.Error(w, "invalid token", http.StatusUnauthorized)
        //     return
        // }

        // claims := token.Claims.(jwt.MapClaims)

        // userID := claims["user_id"].(string)

        ctx := context.WithValue(r.Context(), "user_id", "user_1")

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func GenerateToken() string {
    claims := jwt.MapClaims{
        "user_id": "user-1",
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    tokenString, _ := token.SignedString(jwtKey)

    return tokenString
}