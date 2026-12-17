package config

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DbConn() (*pgxpool.Pool, error) {
	urlString := "postgres://koda:12345@localhost:5433/kodb"
	return pgxpool.New(context.Background(), urlString)
}
