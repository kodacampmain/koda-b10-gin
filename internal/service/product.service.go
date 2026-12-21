package service

import (
	"context"

	"github.com/kodacampmain/koda-b10-gin/internal/dto"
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

func (ps *ProductService) GetAll(ctx context.Context) ([]dto.Product, error) {
	// validasi non-framework
	// return ps.pr.GetAll(ctx)
	p, err := ps.pr.GetAll(ctx)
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
	p, err := ps.pr.GetById(ctx, id)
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
