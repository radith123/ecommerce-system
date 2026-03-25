package repository

import (
    "context"

    "github.com/jackc/pgx/v5"
)

type InventoryRepo struct {
    db *pgx.Conn
}

func NewInventoryRepo(db *pgx.Conn) *InventoryRepo {
    return &InventoryRepo{db: db}
}

func (r *InventoryRepo) IsProcessed(ctx context.Context, orderID string) (bool, error) {
    var exists bool

    err := r.db.QueryRow(ctx,
        "SELECT EXISTS(SELECT 1 FROM processed_orders WHERE order_id=$1)",
        orderID,
    ).Scan(&exists)

    return exists, err
}

func (r *InventoryRepo) MarkProcessed(ctx context.Context, orderID string) error {
    _, err := r.db.Exec(ctx,
        "INSERT INTO processed_orders (order_id) VALUES ($1)",
        orderID,
    )
    return err
}