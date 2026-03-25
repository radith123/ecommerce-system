package repository

import (
    "context"
    "encoding/json"
    "time"

    "github.com/redis/go-redis/v9"
    "github.com/username/ecommerce-system/inventory-service/internal/domain"
    "github.com/jackc/pgx/v5"
)

// type ProductDB interface {
//     GetProduct(ctx context.Context, id string) (*domain.Product, error)
// }

type ProductRepo struct {
    redis *redis.Client
    db    *pgx.Conn
}

func NewProductRepo(r *redis.Client, db *pgx.Conn) *ProductRepo {
    return &ProductRepo{
        redis: r,
        db:    db,
    }
}

func (r *ProductRepo) GetProduct(ctx context.Context, id string) (*domain.Product, error) {
    key := "product:" + id

    // 1. Try Redis
    val, err := r.redis.Get(ctx, key).Result()
    if err == nil {
        var product domain.Product
        if err := json.Unmarshal([]byte(val), &product); err == nil {
            return &product, nil
        }
    }

    // 2. Fallback to DB
    product, err := r.GetProductDB(ctx, id)
    if err != nil {
        return nil, err
    }

    // 3. Store in Redis (cache)
    data, err := json.Marshal(product)
    if err == nil {
        r.redis.Set(ctx, key, data, 5*time.Minute)
    }

    return product, nil
}

func (r *ProductRepo) GetProductDB(ctx context.Context, id string) (*domain.Product, error) {
    query := `
        SELECT id, name, price, stock
        FROM product
        WHERE id = $1
    `

    row := r.db.QueryRow(ctx, query, id)

    var p domain.Product

    err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Stock)
    if err != nil {
        return nil, err
    }

    return &p, nil
}

func (r *ProductRepo) UpdateProduct(ctx context.Context, tx pgx.Tx, productId string, stock int) error {
    _, err := tx.Exec(ctx,
        "UPDATE product SET stock = $1 WHERE id = $2",
        stock, productId,
    )
    return err
}

func (r *ProductRepo) InvalidateCache(ctx context.Context, productID string) {
    key := "product:" + productID
    r.redis.Del(ctx, key)
}