package services

import (
	"errors"
	"time"

	"inventory-management/models"
)

// StockService menjalakan business logic stock
type StockService struct {
	productService *ProductService
	histories		[]models.Stock
	nextID			int
}

// NewStockService membuat StockService baru.
func NewStockService(productService *ProductService) *StockService {
	return &StockService{
		productService: productService,
		histories: []models.Stock{},
		nextID: 1,
	}
}

// StockIn menambahkan stok produk
func (s *StockService) StockIn(productID, quantity int, note string) (models.Stock, error) {
	if quantity <= 0 {
		return models.Stock{}, errors.New("quantity must be greater than zero")
	}

	product, err := s.productService.GetByID(productID)
	if err != nil {
		return models.Stock{}, err
	}

	product.Stock += quantity

	if err := s.productService.Update(*product); err != nil {
		return models.Stock{}, err
	}

	return s.saveHistory(productID, "IN", quantity, note), nil
}

// StockOut mengurangi stock product
func (s *StockService) StockOut(productID, quantity int, note string) (models.Stock, error) {
	if quantity <= 0 {
		return models.Stock{}, errors.New("quantity must be greater than zero")
	}

	product, err := s.productService.GetByID(productID)
	if err != nil {
		return models.Stock{}, err
	}
	
	if product.Stock < quantity {
		return models.Stock{}, errors.New("insufficient stock")
	}

	product.Stock -= quantity

	if err := s.productService.Update(*product); err != nil {
		return models.Stock{}, err
	}

	return s.saveHistory(productID, "OUT", quantity, note), nil
}

// saveHistory menyimpan rewayat perubahan stock.
func (s *StockService) saveHistory(productID int, movementType string, quantity int, note string) models.Stock {
	history := models.Stock {
		ID: s.nextID,
		ProductID: productID,
		Type: movementType,
		Quantity: quantity,
		Note: note,
		CreatedAt: time.Now(),
	}

	s.nextID++
	s.histories = append(s.histories, history)

	return history
}

// GetHistories mengambil seluruh riwayat stok.
func (s *StockService) GetHistories() []models.Stock {
	return s.histories
}