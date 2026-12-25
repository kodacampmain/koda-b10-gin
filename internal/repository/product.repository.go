package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/internal/model"
)

type ProductRepository struct {
}

type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

func NewProductRepository() *ProductRepository {
	return &ProductRepository{}
}

func (pr *ProductRepository) GetAll(ctx context.Context, pool DBTX) ([]model.Product, error) {
	var products []model.Product
	sql := "SELECT id, name, price, stock, category_id FROM products LIMIT 20"
	rows, err := pool.Query(ctx, sql)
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

func (pr *ProductRepository) GetById(ctx context.Context, pool DBTX, id string) (model.Product, error) {
	var product model.Product
	sql := "SELECT id, name, price, stock, category_id FROM products WHERE id=$1"
	args := []any{id}
	row := pool.QueryRow(ctx, sql, args...)
	if err := row.Scan(&product.Id, &product.Name, &product.Price, &product.Stock, &product.CategoryId); err != nil {
		log.Println(err.Error())
		return model.Product{}, errors.New("internal server error")
	}
	return product, nil
}

func (pr *ProductRepository) AddProduct(ctx context.Context, pool DBTX, body dto.Product) (string, error) {
	sql := "INSERT INTO products (name, stock, price, category_id) VALUES ($1,$2,$3,$4) RETURNING id"
	args := []any{body.Name, body.Stock, body.Price}
	if body.CategoryId != nil {
		args = append(args, *body.CategoryId)
	} else {
		args = append(args, nil)
	}
	log.Println(args)
	var id string
	if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
		log.Println(err.Error())
		return "", err
	}
	return id, nil
}

func (pr *ProductRepository) AddProductSupplier(ctx context.Context, pool DBTX, productId string, supplierIds []int) error {
	var sql strings.Builder
	sql.WriteString("INSERT INTO products_suppliers (product_id, supplier_id) VALUES ")
	args := []any{}
	for idx, supplierId := range supplierIds {
		num := (idx * 2) + 1
		fmt.Fprintf(&sql, "($%d,$%d)", num, num+1)
		args = append(args, productId, supplierId)
		if idx != len(supplierIds)-1 {
			sql.WriteString(", ")
		}
	}
	log.Println("step 2", sql.String())
	cmd, err := pool.Exec(ctx, sql.String(), args...)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	if cmd.RowsAffected() == 0 {
		log.Println("failed insert")
		return errors.New("failed insert")
	}
	return nil
}

// INSERT INTO products_suppliers (product_id, supplier_id) VALUES
// (1,2),
// (1,3),
// (1,4),
// (1,5);
