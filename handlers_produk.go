package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// listProduk godoc
// @Summary      Ambil semua produk
// @Tags         produk
// @Produce      json
// @Success      200  {array}   Produk
// @Router       /api/produk [get]
func listProduk(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(produk)
}

// createProduk godoc
// @Summary      Tambah produk
// @Tags         produk
// @Accept       json
// @Produce      json
// @Param        body  body      Produk  true  "Produk baru"
// @Success      201   {object}  Produk
// @Failure      400   {string}  string
// @Router       /api/produk [post]
func createProduk(w http.ResponseWriter, r *http.Request) {
	var produkBaru Produk
	if err := json.NewDecoder(r.Body).Decode(&produkBaru); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
		return
	}

	produkBaru.ID = len(produk) + 1
	produk = append(produk, produkBaru)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(produkBaru)
}

// getProdukByID godoc
// @Summary      Ambil detail satu produk
// @Tags         produk
// @Produce      json
// @Param        id   path      int  true  "Produk ID"
// @Success      200  {object}  Produk
// @Failure      400  {string}  string
// @Failure      404  {string}  string
// @Router       /api/produk/{id} [get]
func getProdukByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
	idStr = strings.TrimSuffix(idStr, "/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Produk ID", http.StatusBadRequest)
		return
	}

	for _, p := range produk {
		if p.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)
			return
		}
	}
	http.Error(w, "Produk belum ada", http.StatusNotFound)
}

// updateProduk godoc
// @Summary      Update produk
// @Tags         produk
// @Accept       json
// @Produce      json
// @Param        id    path      int     true  "Produk ID"
// @Param        body  body      Produk  true  "Data produk"
// @Success      200   {object}  Produk
// @Failure      400   {string}  string
// @Failure      404   {string}  string
// @Router       /api/produk/{id} [put]
func updateProduk(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
	idStr = strings.TrimSuffix(idStr, "/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Produk ID", http.StatusBadRequest)
		return
	}

	var update Produk
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	for i := range produk {
		if produk[i].ID == id {
			update.ID = id
			produk[i] = update

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(update)
			return
		}
	}
	http.Error(w, "Produk Belum Ada", http.StatusNotFound)
}

// deleteProduk godoc
// @Summary      Hapus produk
// @Tags         produk
// @Produce      json
// @Param        id   path      int  true  "Produk ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {string}  string
// @Failure      404  {string}  string
// @Router       /api/produk/{id} [delete]
func deleteProduk(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/produk/")
	idStr = strings.TrimSuffix(idStr, "/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Produk ID", http.StatusBadRequest)
		return
	}

	for i, p := range produk {
		if p.ID == id {
			produk = append(produk[:i], produk[i+1:]...)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "sukses delete",
			})
			return
		}
	}
	http.Error(w, "Produk Belum Ada", http.StatusNotFound)
}
