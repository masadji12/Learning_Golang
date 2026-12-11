package repositories

import (
	"errors"
	"exercise/models"
)

// ProductRepository menyimpan data produk sementara
type ProductRepository struct {
	products []models.Product
	nextID int
}

// NewProductRepository membuat repository baru.
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: []models.Product{},
		nextID: 1,
	}
}

// FindAll mengambil semua product.
func (r *ProductRepository) FindAll() []models.Product {
	return r.products
}

// FindByID mencari product berdasarkan ID.
func (r *ProductRepository) FindByID(id int) (*models.Product, error) {
	for i := range r.products {
		if r.products[i].ID == id {
			return &r.products[i], nil
		}
	}

	return nil, errors.New("product not found")
}