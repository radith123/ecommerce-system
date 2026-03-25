package repository

import (
    "context"
    "log"

    "github.com/jackc/pgx/v5"
)

func NewDB(connStr string) *pgx.Conn {
    conn, err := pgx.Connect(context.Background(), connStr)
    if err != nil {
        log.Fatal("cannot connect to db:", err)
    }

    return conn
}