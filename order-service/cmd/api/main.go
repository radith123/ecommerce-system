package main

import (
    "log"
    "net/http"

    "github.com/username/ecommerce-system/order-service/internal/config"
    "github.com/username/ecommerce-system/order-service/internal/handler"
    "github.com/username/ecommerce-system/order-service/internal/infra"
    "github.com/username/ecommerce-system/order-service/internal/repository"
    "github.com/username/ecommerce-system/order-service/internal/service"
)

func main() {
    cfg := config.Load()

    log.Println("server running on port db", cfg.DBUrl)
    db := repository.NewDB(cfg.DBUrl)

    repo := repository.NewOrderRepo(db)
    paymentClient := infra.NewPaymentClient(cfg.PaymentURL)

	producer := infra.NewKafkaProducer([]string{cfg.KafkaBroker})

	redisClient := infra.NewRedisClient(cfg.RedisAddr)

	repoProduct := repository.NewProductRepo(redisClient, db)

	svc := service.NewOrderService(repo, db, paymentClient, producer, repoProduct)
    h := handler.NewHandler(svc)

	infra.InitMetrics()

    log.Println("server running on port", cfg.Port)
    http.ListenAndServe(":"+cfg.Port, h.Routes(redisClient))
}