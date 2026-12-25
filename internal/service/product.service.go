package service

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/internal/repository"
)

type ProductService struct {
	pr   *repository.ProductRepository
	pool *pgxpool.Pool
}

func NewProductService(pr *repository.ProductRepository, pool *pgxpool.Pool) *ProductService {
	return &ProductService{
		pr:   pr,
		pool: pool,
	}
}

func (ps *ProductService) GetAll(ctx context.Context) ([]dto.Product, error) {
	// validasi non-framework
	// return ps.pr.GetAll(ctx)
	p, err := ps.pr.GetAll(ctx, ps.pool)
	if err != nil {
		return []dto.Product{}, err
	}
	products := make([]dto.Product, 0, len(p))
	for _, product := range p {
		products = append(products, dto.Product{
			Id:         product.Id,
			Name:       product.Name,
			Price:      product.Price,
			Stock:      product.Stock,
			CategoryId: product.CategoryId,
		})
	}
	return products, nil
}

func (ps *ProductService) GetById(ctx context.Context, id string) (dto.Product, error) {
	p, err := ps.pr.GetById(ctx, ps.pool, id)
	if err != nil {
		return dto.Product{}, err
	}
	return dto.Product{
		Id:         p.Id,
		Name:       p.Name,
		Price:      p.Price,
		Stock:      p.Stock,
		CategoryId: p.CategoryId,
	}, nil
}

func (ps *ProductService) AddProduct(ctx context.Context, body dto.Product) error {
	// pgx.BeginFunc()
	tx, err := ps.pool.Begin(ctx)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	defer tx.Rollback(ctx)
	id, err := ps.pr.AddProduct(ctx, tx, body)
	if err != nil {
		return err
	}
	if err := ps.pr.AddProductSupplier(ctx, tx, id, body.Suppliers); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		log.Println(err.Error())
		return err
	}
	return nil
}
