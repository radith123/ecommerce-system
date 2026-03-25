package repository

import (
    "context"

    "github.com/username/ecommerce-system/order-service/internal/domain"
    "github.com/jackc/pgx/v5"
)

type orderRepo struct {
    db *pgx.Conn
}

func NewOrderRepo(db *pgx.Conn) domain.OrderRepository {
    return &orderRepo{db: db}
}

func (r *orderRepo) CreateTx(ctx context.Context, tx pgx.Tx, order *domain.Order) error {
    _, err := tx.Exec(ctx,
        "INSERT INTO orders (id, user_id, amount, product_id) VALUES ($1,$2,$3,$4)",
        order.ID, order.UserID, order.Amount, order.ProductID,
    )
    return err
}