
package routes

import (
    "net/http"

    "inventory-management/handlers"
    "inventory-management/middleware"
    "inventory-management/repositories"
    "inventory-management/services"
)

// SetupRoutes mendaftarkan seluruh endpoint aplikasi.
func SetupRoutes() http.Handler {
    // Repository
    productRepository := repositories.NewProductRepository()

    // Services
    productService := services.NewProductService(productRepository)
    stockService := services.NewStockService(productService)

    // Handlers
    productHandler := handlers.NewProductHandler(productService)
    stockHandler := handlers.NewStockHandler(stockService)

    // Membuat HTTP router.
    mux := http.NewServeMux()

    // Product endpoints.
    mux.HandleFunc("GET /products", productHandler.GetAll)
    mux.HandleFunc("GET /products/{id}", productHandler.GetByID)
    mux.HandleFunc("POST /products", productHandler.Create)
    mux.HandleFunc("PUT /products/{id}", productHandler.Update)
    mux.HandleFunc("DELETE /products/{id}", productHandler.Delete)

    // Stock endpoints.
    mux.HandleFunc("POST /products/{id}/stock-in", stockHandler.StockIn)
    mux.HandleFunc("POST /products/{id}/stock-out", stockHandler.StockOut)
    mux.HandleFunc("GET /stock-histories", stockHandler.GetHistories)

    // Semua request melewati Logger middleware.
    return middleware.Logger(mux)
}
