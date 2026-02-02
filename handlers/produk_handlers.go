// handlers: HTTP layer (controller). Parse request, validasi ringan, panggil service, kirim response.

package handlers

import (
	"encoding/json"
	"kasir-api/services"
	"net/http"
)

type ProductHandler struct {
	// Handler = "pelayan": menerima HTTP request lalu meneruskan pekerjaan ke service.
	service *services.ProductService
}

// NewProductHandler ibarat HR/manager yang "menugaskan" koki (service) ke pelayan (handler),
// supaya pelayan tahu harus meminta proses ke siapa saat ada request product.
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// HandleProducts - GET /api/produk
func (h *ProductHandler) HandleProducts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAll(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}
