package service

import (
	"log"
    "context"
    "errors"

    // "github.com/google/uuid"
	"encoding/json"
    "github.com/jackc/pgx/v5"
    "github.com/username/ecommerce-system/order-service/internal/domain"
    "github.com/username/ecommerce-system/order-service/internal/infra"
    "github.com/username/ecommerce-system/order-service/internal/repository"
)

type OrderService struct {
    repo    domain.OrderRepository
    db      *pgx.Conn
    payment *infra.PaymentClient
    producer *infra.KafkaProducer
    productRepo *repository.ProductRepo
}

func NewOrderService(r domain.OrderRepository, db *pgx.Conn, p *infra.PaymentClient, prod *infra.KafkaProducer, productRepo *repository.ProductRepo) *OrderService {
    return &OrderService{
        repo:    r,
        db:      db,
        payment: p,
		producer: prod,
        productRepo: productRepo,
    }
}

// func (s *OrderService) Create(ctx context.Context, order *domain.Order) error {
//     tx, err := s.db.Begin(ctx)
//     if err != nil {
//         return err
//     }
//     defer tx.Rollback(ctx)

//     // 1. Save order (PENDING)
//     err = s.repo.CreateTx(ctx, tx, order)
//     if err != nil {
//         return err
//     }

//     // 2. Call payment
//     err = s.payment.Pay(ctx)
//     if err != nil {
//         return err
//     }

//     // 3. Commit
//     return tx.Commit(ctx)
// }

type OrderCreatedEvent struct {
    OrderID string `json:"order_id"`
    UserID  string `json:"user_id"`
	ProductID string `json:"product_id"`
	Amount    int    `json:"amount"`
}

func (s *OrderService) Create(ctx context.Context, order *domain.Order) error {
    tx, err := s.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    product, err := s.productRepo.GetProduct(ctx, order.ProductID)
    if err != nil {
        return err
    }

    if product.Stock < order.Amount {
        return errors.New("Product Out of stock")
    }

    err = s.repo.CreateTx(ctx, tx, order)
    if err != nil {
        return err
    }

    err = s.payment.Pay(ctx)
    if err != nil {
        return err
    }

    err = tx.Commit(ctx)
    if err != nil {
        return err
    }

    // publish event AFTER commit
    event := OrderCreatedEvent{
        OrderID: order.ID,
        UserID:  order.UserID,
        ProductID: order.ProductID,
        Amount:    order.Amount,
    }
	
    log.Println("Message Kafka :", event.UserID)

    data, _ := json.Marshal(event)

    return s.producer.Publish(ctx, []byte(order.ID), data)
}