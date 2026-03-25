package service

import (
	"log"
    "context"
    "errors"

    // "github.com/google/uuid"
	// "encoding/json"
    "github.com/jackc/pgx/v5"
    // "github.com/username/ecommerce-system/inventory-service/internal/domain"
    "github.com/username/ecommerce-system/inventory-service/internal/infra"
    "github.com/username/ecommerce-system/inventory-service/internal/repository"
)

type StockService struct {
    db      *pgx.Conn
    productRepo *repository.ProductRepo
	inventoryRepo *repository.InventoryRepo
}

func NewStockService(db *pgx.Conn, inventoryRepo *repository.InventoryRepo, productRepo *repository.ProductRepo) *StockService {
    return &StockService{
        db:      db,
        productRepo: productRepo,
		inventoryRepo: inventoryRepo,
    }
}

type OrderCreatedEvent struct {
	OrderID   string `json:"order_id"`
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
	Amount    int    `json:"amount"`
}

func (s *StockService) ProcessKafkaStock(ctx context.Context){
	reader := infra.NewKafkaReader()
	dlqProducer := infra.NewDLQProducer()

	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down...")
			return

		default:
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				log.Println("kafka error:", err)
				continue
			}

			log.Println("raw message:", string(msg.Value))

			var event OrderCreatedEvent
			if err := infra.Decode(msg.Value, &event); err != nil {
				log.Println("invalid message:", err)
				continue
			}

			err = s.retry(3, func() error {
				return s.processEvent(ctx, event)
			})

			if err != nil {
				log.Println("sending to DLQ:", event.OrderID)

				_ = dlqProducer.WriteMessages(ctx, infra.KafkaMessage(msg.Key, msg.Value))
			}
		}
	}
}

func (s *StockService) processEvent(ctx context.Context, event OrderCreatedEvent) error {
	// idempotency
	err := s.inventoryRepo.MarkProcessed(ctx, event.OrderID)
	if err != nil {
		return err
	}

	// business logic
	if err := s.updateStock(ctx, event); err != nil {
		return err
	}

	return nil
}

func (s *StockService) updateStock(ctx context.Context, event OrderCreatedEvent) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	product, err := s.productRepo.GetProduct(ctx, event.ProductID)
	if err != nil {
		return err
	}

	if product.Stock < event.Amount {
		return errors.New("not enough stock")
	}

	remainStock := product.Stock - event.Amount

	err = s.productRepo.UpdateProduct(ctx, tx, product.ID, remainStock)
	if err != nil {
		return err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return err
	}

	s.productRepo.InvalidateCache(ctx, product.ID)

	return nil
}

func (s *StockService) retry(attempts int, fn func() error) error {
	var err error

	for i := 0; i < attempts; i++ {
		err = fn()
		if err == nil {
			return nil
		}

		log.Println("retrying...", i+1, err)
	}

	return err
}