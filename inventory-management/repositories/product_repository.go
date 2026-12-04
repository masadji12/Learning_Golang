package repositories

import (
	"errors"

	"inventory-management/models"
)

// ProductRepository menyimpan data produk sementara
type ProductRepository struct {
	products []models.Product
	nextID	int
}

// NewProductRepository membuat repository baru.
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: []models.Product{},
		nextID: 1,
	}
}

// FindAll mengambil semua produk.
func (r *ProductRepository) FindAll() []models.Product {
	return r.products
}

// FindByID	mencari produk berdasarkan ID.
func (r *ProductRepository) FindByID(id int) (*models.Product, error) {
	for i := range r.products {
		if r.products[i].ID == id {
			if r.products[i].ID == id {
				return &r.products[i], nil
			}
		}
	}

	return nil, errors.New("product not found")
}

// Create menyimpan product baru.
func (r *ProductRepository) Create(product models.Product) models.Product {
	product.ID = r.nextID
	r.nextID++

	r.products = append(r.products, product)

	return product
}

// Update memperbarui product
func (r *ProductRepository) Update(product models.Product) error {
	for i := range r.products {
		if r.products[i].ID == product.ID {
			r.products[i] = product
			return nil
		}
	}
	
	return errors.New("product not found")
}

// Delete menghapus produk berdasarkan ID.
func (r *ProductRepository) Delete(id int) error {
	for i := range r.products {
		if r.products[i].ID == id {
			r.products = append(
				r.products[:i],
				r.products[i+1:]..., 
			)

			return nil
		}
	}

	return errors.New("product not found")
}