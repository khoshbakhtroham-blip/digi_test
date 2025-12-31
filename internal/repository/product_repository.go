package repository

import "github.com/khoshbakhtroham-blip/digi_test/internal/domain"

type ProductRepository interface {
	GetAllProducts() ([]domain.Product, error)
}
