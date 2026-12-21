package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/model"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		pool: pool,
	}
}

func (pr *ProductRepository) GetAll(ctx context.Context) ([]model.Product, error) {
	var products []model.Product
	sql := "SELECT id, name, price, stock, category_id FROM products LIMIT 20"
	rows, err := pr.pool.Query(ctx, sql)
	if err != nil {
		log.Println(err.Error())
		return []model.Product{}, errors.New("internal server error")
	}
	defer rows.Close()
	for rows.Next() {
		var product model.Product
		if err := rows.Scan(&product.Id, &product.Name, &product.Price, &product.Stock, &product.CategoryId); err != nil {
			log.Println(err.Error())
			return []model.Product{}, errors.New("internal server error")
		}
		products = append(products, product)
	}
	return products, nil
}

func (pr *ProductRepository) GetById(ctx context.Context, id string) (model.Product, error) {
	var product model.Product
	sql := "SELECT id, name, price, stock, category_id FROM products WHERE id=$1"
	args := []any{id}
	row := pr.pool.QueryRow(ctx, sql, args...)
	if err := row.Scan(&product.Id, &product.Name, &product.Price, &product.Stock, &product.CategoryId); err != nil {
		log.Println(err.Error())
		return model.Product{}, errors.New("internal server error")
	}
	return product, nil
}
