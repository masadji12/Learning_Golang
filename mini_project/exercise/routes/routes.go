package routes

import (
	"exercise/handlers"
	"exercise/middlewares"
	"exercise/repositories"
	"exercise/services"
	"net/http"
)

func SetupRoutes() http.Handler {
	// Repository
	productRepository := repositories.NewProductRepository()

	// Services
	productService := services.NewProductService(productRepository)

	// Handlers
	productHandler := handlers.NewProductHandler(productService)

	// Membuat HTTP Router
	mux := http.NewServeMux()

	mux.HandleFunc("GET /products", productHandler.GetAll)
	mux.HandleFunc("GET /products/{id}", productHandler.GetByID)

	return middlewares.Logger(mux)
}