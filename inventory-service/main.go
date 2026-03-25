package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/username/ecommerce-system/inventory-service/internal/infra"
	"github.com/username/ecommerce-system/inventory-service/internal/repository"
	"github.com/username/ecommerce-system/inventory-service/internal/config"
	"github.com/username/ecommerce-system/inventory-service/internal/service"
)

func main() {
	
    cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// DB
	db, err := repository.NewDB(cfg.DBUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close(ctx)

	redisClient := infra.NewRedisClient(cfg.RedisAddr)

	repoInventory := repository.NewInventoryRepo(db)
	repoProduct := repository.NewProductRepo(redisClient, db)

	svc := service.NewStockService(db, repoInventory, repoProduct)
	svc.ProcessKafkaStock(ctx)
}

