package main

import (
	"encoding/json"
	"net/http"
	"fmt"
)

type Produk struct {
	ID int `json:"id"`
	Nama string `json:"nama"`
	Harga int `json:"harga"`
	Stok int `json:"stok"`
}

var produk = []Produk{
	{ID: 1, Nama: "Indomie Goreng", Harga: 3500, Stok: 10},
	{ID: 2, Nama: "Vitacimin", Harga: 1000, Stok: 40},
}

func main(){
	//localhost:9090/api/produk
	http.HandleFunc("/api/produk", func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Contet-Type", "application/json")
		json.NewEncoder(w).Encode(produk)
	})

	//localhost:9090/health
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "OK",
			"message": "API Running",
		})
	})

	fmt.Println("Server running di localhost:9090")
	err := http.ListenAndServe(":9090", nil)
	if err != nil{
		fmt.Println("Gagal running server")
	}
}