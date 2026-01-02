package service

import (
	"errors"

	"github.com/khoshbakhtroham-blip/digi_test/internal/domain"
	"github.com/khoshbakhtroham-blip/digi_test/internal/repository"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(r repository.ProductRepository) *ProductService {
	return &ProductService{repo: r}
}

func (s *ProductService) GetAllProducts() ([]domain.Product, error) {
	return s.repo.GetAllProducts()
}

func (s *ProductService) GetProductByID(id int64) (*domain.Product, error) {
	return s.repo.GetProductByID(id)
}

func (s *ProductService) CreateProduct(p *domain.Product) error {
	if p.Price <= 0 {
		return errors.New("Price must be greater than zero")
	}

	return s.repo.CreateProduct(p)
}
