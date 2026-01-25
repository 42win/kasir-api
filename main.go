package main

import (
	"fmt"
	"net/http"
	"os"

	_ "kasir-api/docs" // ✅ swagger docs (hasil swag init)
)

// @title           Kasir API
// @version         1.0
// @description     API latihan untuk produk dan kategori
// @BasePath        /

func main() {
	registerRoutes()

	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}
	addr := "0.0.0.0:" + port

	fmt.Println("Server running di", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Println("Gagal running server:", err)
	}
}
