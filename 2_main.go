package main

import (
	"net/http"
	"fmt"
)

func main(){
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("OK"))
	})  // localhost:9090/health
	fmt.Println("Server running di localhost:9090")
	err := http.ListenAndServe(":9090", nil)
	if err != nil{
		fmt.Println("Gagal running server")
	}
}

// testing di localhost:9090/health
// output : ok