package main

import (
	"net/http"

	"kasir-api/handlers"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"OK","message":"API Running"}`))
}

func registerRoutes(productHandler *handlers.ProductHandler) {
	// health
	http.HandleFunc("/health", healthHandler)

	// swagger
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// products
	http.HandleFunc("/api/produk", productHandler.HandleProducts)
	http.HandleFunc("/api/produk/", productHandler.HandleProductByID)
}
