package services

import (
	"errors"
	"strings"

	"inventory-management/models"
	"inventory-management/repositories"
)

// ProductService menjalankan business logic produk.
type ProductService struct {
	repository *repositories.ProductRepository
}

// NewProductService membuat ProductService baru.
func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{
		repository: repo,
	}
}

// GetAll mengambil semua produk
func (s *ProductService) GetAll() []models.Product {
	return s.repository.FindAll()
}

// GetByID mengambil produk sesuai id
func (s *ProductService) GetByID(id int) (*models.Product, error) {
	if id <= 0 {
		return nil, errors.New("Invalid product ID")
	}

	return s.repository.FindByID(id)
}

// Create memvalidasi dan membuat produk baru
func (s *ProductService) Create(product models.Product) (models.Product, error) {
	product.Name = strings.TrimSpace(product.Name)
	product.Category = strings.TrimSpace(product.Category)

	if product.Name == "" {
		return models.Product{}, errors.New("product name is required")
	}

	if product.Category == "" {
		return models.Product{}, errors.New("product category is required")
	}

	if product.Price <= 0 {
		return models.Product{}, errors.New("price must be greater than zero")
	}

	if product.Stock < 0 {
		return models.Product{}, errors.New("Stock cannot be negative")
	}

	return s.repository.Create(product), nil
}

// Update memperbarui data produk.
func (s *ProductService) Update(product models.Product) error {
	product.Name = strings.TrimSpace(product.Name)
	product.Category = strings.TrimSpace(product.Category)

	if product.ID <= 0 {
		return errors.New("invalid product ID")
	}

	if product.Name == "" {
		return errors.New("product name is required")
	}

	if product.Price <= 0 {
		return errors.New("price must be greater than zero")
	}

	if product.Stock < 0 {
		return errors.New("stock cannot be negative")
	}

	return s.repository.Update(product)
}

// Delete menghapus produk
func (s *ProductService) Delete(id int) error {
	if id <= 0 {
		return errors.New("Invalid product ID")
	}

	return s.repository.Delete(id)
}