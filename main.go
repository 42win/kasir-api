package main

import (
	"fmt"
	"net/http"
	"os"
)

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
