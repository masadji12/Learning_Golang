package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"inventory-management/models"
	"inventory-management/services"
	"inventory-management/utils"
)

// ProductHandler menangani HTTP request untuk produk
type ProductHandler struct {
	service *services.ProductService
}

// NewProductHandler membuat handler produk.
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// GetAll menanangani GET /products.
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products := h.service.GetAll()

	utils.Success(w, http.StatusOK, "Products retrieved successfully", products)
}

// GetByID menangani GET /products/{id}.
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	product, err := h.service.GetByID(id)
	if err != nil {
		utils.Error(w, http.StatusNotFound, err.Error())
		return
	}

	utils.Success(w, http.StatusOK, "Product retrieved successfully", product)
}

// Create menangani POST /products.
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var product models.Product

	// Decode membaca JSON request body ke struct Product.
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	createdProduct, err := h.service.Create(product)
	if err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.Success(w, http.StatusCreated, "Product created successfully", createdProduct)
}

// Update menangani PUT /products/{id}.
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var product models.Product

	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	// ID dari URL menjadi sumber ID digunakan.
	product.ID = id

	if err := h.service.Update(product); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.Success(w, http.StatusOK, "Product updated successfully", product)
}

// Delete menangani DELETE /products/{id}.
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	if err := h.service.Delete(id); err != nil {
		utils.Error(w, http.StatusNotFound, err.Error())
		return
	}

	utils.Success(w, http.StatusOK, "Product deleted successfully", nil)
}