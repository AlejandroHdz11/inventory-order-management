package service

import (
	"context"

	"github.com/AlejandroHdz11/inventory-order-management-v1/backend/internal/domain"
)

// ProductService implements domain.ProductService
type ProductService struct {
	productRepo domain.ProductRepository
}

// NewProductService creates a new ProductService
func NewProductService(productRepo domain.ProductRepository) *ProductService {
	return &ProductService{
		productRepo: productRepo,
	}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(ctx context.Context, product *domain.Product) error {
	return s.productRepo.Create(ctx, product)
}

// GetProducts retrieves all products
func (s *ProductService) GetProducts(ctx context.Context) ([]*domain.Product, error) {
	return s.productRepo.GetAll(ctx)
}

// GetAvailableProducts retrieves products with stock > 0
func (s *ProductService) GetAvailableProducts(ctx context.Context) ([]*domain.Product, error) {
	return s.productRepo.GetAvailable(ctx)
}
