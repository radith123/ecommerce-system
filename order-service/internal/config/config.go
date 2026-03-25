package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

type Config struct {
    Port         string
    DBUrl        string
    RedisAddr    string
    KafkaBroker  string
    PaymentURL   string
    JWTSecret    string
}

func Load() *Config {
    err := godotenv.Load()
    if err != nil {
        log.Println(".env not found, using system env")
    }

    return &Config{
        Port:        getEnv("PORT", "8080"),
        DBUrl:       getEnv("DB_URL", ""),
        RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
        KafkaBroker: getEnv("KAFKA_BROKER", "localhost:9092"),
        PaymentURL:  getEnv("PAYMENT_URL", ""),
        JWTSecret:   getEnv("JWT_SECRET", ""),
    }
}

func getEnv(key, fallback string) string {
    val := os.Getenv(key)
    if val == "" {
        return fallback
    }
    return val
}