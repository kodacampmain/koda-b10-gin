package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

func DbConn() (*pgxpool.Pool, error) {
	// urlString := "postgres://koda:12345@localhost:5433/kodb"
	args := make([]any, 0, 5)
	args = append(args, os.Getenv("DB_USER"))
	args = append(args, os.Getenv("DB_PASS"))
	args = append(args, os.Getenv("DB_HOST"))
	port, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil {
		log.Fatal("invalid db port", port)
	}
	args = append(args, port)
	args = append(args, os.Getenv("DB_NAME"))
	dburl := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", args...)
	return pgxpool.New(context.Background(), dburl)
}
