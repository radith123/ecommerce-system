package repository

import (
	"context"
    "log"
	
	"github.com/jackc/pgx/v5"
)

func NewDB(connString string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), connString)
    if err != nil {
        log.Fatal("cannot connect to db:", err)
		return nil, err
    }

    return conn, nil
}