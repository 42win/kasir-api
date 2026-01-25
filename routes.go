package main

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"OK","message":"API Running"}`))
}

func registerRoutes() {
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// /api/produk/{id}
	http.HandleFunc("/api/produk/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getProdukByID(w, r)
		} else if r.Method == "PUT" {
			updateProduk(w, r)
		} else if r.Method == "DELETE" {
			deleteProduk(w, r)
		}
	})

	// /api/produk
	http.HandleFunc("/api/produk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			listProduk(w, r)
		} else if r.Method == "POST" {
			createProduk(w, r)
		}
	})

	// /api/categories/{id}
	http.HandleFunc("/api/categories/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getCategoryByID(w, r)
		} else if r.Method == "PUT" {
			updateCategory(w, r)
		} else if r.Method == "DELETE" {
			deleteCategory(w, r)
		}
	})

	// /api/categories
	http.HandleFunc("/api/categories", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			listCategories(w, r)
		} else if r.Method == "POST" {
			createCategory(w, r)
		}
	})

	// /health
	http.HandleFunc("/health", healthHandler)
}
