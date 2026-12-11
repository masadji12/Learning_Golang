
package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "inventory-management/services"
    "inventory-management/utils"
)

// StockHandler menangani HTTP request untuk stok.
type StockHandler struct {
    service *services.StockService
}

// NewStockHandler membuat handler stok.
func NewStockHandler(service *services.StockService) *StockHandler {
    return &StockHandler{
        service: service,
    }
}

// StockRequest adalah bentuk JSON untuk stock in/out.
type StockRequest struct {
    Quantity int    `json:"quantity"`
    Note     string `json:"note"`
}

// StockIn menangani POST /products/{id}/stock-in.
func (h *StockHandler) StockIn(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        utils.Error(w, http.StatusBadRequest, "Invalid product ID")
        return
    }

    var request StockRequest

    if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
        utils.Error(w, http.StatusBadRequest, "Invalid JSON request")
        return
    }

    history, err := h.service.StockIn(id, request.Quantity, request.Note)
    if err != nil {
        utils.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.Success(w, http.StatusOK, "Stock added successfully", history)
}

// StockOut menangani POST /products/{id}/stock-out.
func (h *StockHandler) StockOut(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.PathValue("id"))
    if err != nil {
        utils.Error(w, http.StatusBadRequest, "Invalid product ID")
        return
    }

    var request StockRequest

    if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
        utils.Error(w, http.StatusBadRequest, "Invalid JSON request")
        return
    }

    history, err := h.service.StockOut(id, request.Quantity, request.Note)
    if err != nil {
        utils.Error(w, http.StatusBadRequest, err.Error())
        return
    }

    utils.Success(w, http.StatusOK, "Stock removed successfully", history)
}

// GetHistories menangani GET /stock-histories.
func (h *StockHandler) GetHistories(w http.ResponseWriter, r *http.Request) {
    histories := h.service.GetHistories()

    utils.Success(w, http.StatusOK, "Stock histories retrieved successfully", histories)
}
