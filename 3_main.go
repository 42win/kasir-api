package main

import (
	"net/http"
	"fmt"
	"encoding/json"
)

func main(){
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "OK",
			"message": "API Running",
		})
	})  // localhost:9090/health
	fmt.Println("Server running di localhost:9090")
	err := http.ListenAndServe(":9090", nil)
	if err != nil{
		fmt.Println("Gagal running server")
	}
}