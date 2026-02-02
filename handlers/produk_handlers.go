package handlers

import "kasir-api/services"

type ProductHandler struct {
	// Handler = "pelayan": menerima HTTP request lalu meneruskan pekerjaan ke service.
	service *services.ProductService
}

// NewProductHandler ibarat HR/manager yang "menugaskan" koki (service) ke pelayan (handler),
// supaya pelayan tahu harus meminta proses ke siapa saat ada request product.
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}
