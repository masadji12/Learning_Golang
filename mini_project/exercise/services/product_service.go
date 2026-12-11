package services

import (
	"errors"
	"exercise/models"
	"exercise/repositories"
)

// ProductService menjalankan bussiness logic product.
type ProductService struct {
	repository *repositories.ProductRepository
}

// NewProductService membuat ProductService baru.
func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{
		repository: repo,
	}
}

// GetAll mengambil semua product.
func (s *ProductService) GetAll() []models.Product {
	return s.repository.FindAll()
}

// GetByID mengambil semua product.
func (s *ProductService) GetByID(id int) (*models.Product, error) {
	if id < 0 {
		return nil, errors.New("Invalid product ID")
	}

	return s.repository.FindByID(id)
}