package handlers

import (
	"exercise/services"
	"exercise/utils"
	"net/http"
	"strconv"
)

// ProductHandler menangani HTTP request untuk product
type ProductHandler struct {
	service *services.ProductService
}

// NewProductHandler membuat handler product.
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// GetAll menangani GET /products.
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products := h.service.GetAll()

	utils.Success(w, http.StatusOK, "Products retrieved successfully", products)
}


// GetByID menangani GET /products/{id}.
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		utils.Error(w, http.StatusBadRequest, "Invalid Product ID")
		return
	}

	product, err := h.service.GetByID(id)
	if err != nil {
		utils.Error(w, http.StatusNotFound, err.Error())
		return
	}

	utils.Success(w, http.StatusOK, "Product retrievec successfully", product)
}