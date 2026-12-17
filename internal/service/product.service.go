package service

import (
	"context"

	"github.com/kodacampmain/koda-b10-gin/internal/model"
	"github.com/kodacampmain/koda-b10-gin/internal/repository"
)

type ProductService struct {
	pr *repository.ProductRepository
}

func NewProductService(pr *repository.ProductRepository) *ProductService {
	return &ProductService{
		pr: pr,
	}
}

func (ps *ProductService) GetAll(ctx context.Context) ([]model.Product, error) {
	// validasi non-framework
	// return ps.pr.GetAll(ctx)
	products, err := ps.pr.GetAll(ctx)
	return products, err
}

func (ps *ProductService) GetById(ctx context.Context, id string) (model.Product, error) {
	return ps.pr.GetById(ctx, id)
}
