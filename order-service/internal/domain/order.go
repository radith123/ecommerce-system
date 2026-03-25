package domain

import (
    "context"

    "github.com/jackc/pgx/v5"
)

type Order struct {
    ID     string
    UserID string
    Amount int
    ProductID string
}

type OrderRepository interface {
    CreateTx(ctx context.Context, tx pgx.Tx, order *Order) error
}