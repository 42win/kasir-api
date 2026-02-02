// handlers: HTTP layer (controller). Parse request, validasi ringan, panggil service, kirim response.
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"kasir-api/models"
	"kasir-api/services"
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

// HandleProducts godoc
// @Summary      Ambil semua produk / tambah produk
// @Description  GET untuk list produk, POST untuk tambah produk
// @Tags         produk
// @Accept       json
// @Produce      json
// @Success      200  {array}   models.Product
// @Success      201  {object}  models.Product
// @Failure      400  {string}  string
// @Failure      405  {string}  string
// @Router       /api/produk [get]
// @Router       /api/produk [post]
func (h *ProductHandler) HandleProducts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAll(w, r)
	case http.MethodPost:
		h.Create(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetAll godoc
// @Summary      Ambil semua produk
// @Tags         produk
// @Produce      json
// @Success      200  {array}   models.Product
// @Failure      500  {string}  string
// @Router       /api/produk [get]
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(products)
}

// Create godoc
// @Summary      Tambah produk
// @Tags         produk
// @Accept       json
// @Produce      json
// @Param        body  body      models.Product  true  "Produk baru"
// @Success      201   {object}  models.Product
// @Failure      400   {string}  string
// @Failure      500   {string}  string
// @Router       /api/produk [post]
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.Create(&product); err != nil {
		// kalau error validasi bisnis → 400; kalau error DB → 500 (sesuaikan di service)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(product)
}

// HandleProductByID godoc
// @Summary      Ambil / update / hapus produk berdasarkan ID
// @Description  GET untuk detail, PUT untuk update, DELETE untuk hapus
// @Tags         produk
// @Accept       json
// @Produce      json
// @Param        id    path      int            true  "Produk ID"
// @Param        body  body      models.Product false "Data produk (untuk PUT)"
// @Success      200   {object}  models.Product
// @Failure      400   {string}  string
// @Failure      404   {string}  string
// @Failure      405   {string}  string
// @Router       /api/produk/{id} [get]
// @Router       /api/produk/{id} [put]
// @Router       /api/produk/{id} [delete]
func (h *ProductHandler) HandleProductByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetByID(w, r)
	case http.MethodPut:
		h.Update(w, r)
	case http.MethodDelete:
		h.Delete(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetByID godoc
// @Summary      Ambil detail satu produk
// @Tags         produk
// @Produce      json
// @Param        id   path      int  true  "Produk ID"
// @Success      200  {object}  models.Product
// @Failure      400  {string}  string
// @Failure      404  {string}  string
// @Router       /api/produk/{id} [get]
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.URL.Path, "/api/produk/")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	product, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(product)
}

// Update godoc
// @Summary      Update produk
// @Tags         produk
// @Accept       json
// @Produce      json
// @Param        id    path      int            true  "Produk ID"
// @Param        body  body      models.Product true  "Data produk"
// @Success      200   {object}  models.Product
// @Failure      400   {string}  string
// @Failure      404   {string}  string
// @Router       /api/produk/{id} [put]
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.URL.Path, "/api/produk/")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	var product models.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	product.ID = id

	if err := h.service.Update(&product); err != nil {
		// kalau service bisa bedakan not found vs bad request, status code bisa disesuaikan
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(product)
}

// Delete godoc
// @Summary      Hapus produk
// @Tags         produk
// @Produce      json
// @Param        id   path      int  true  "Produk ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {string}  string
// @Failure      500  {string}  string
// @Router       /api/produk/{id} [delete]
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.URL.Path, "/api/produk/")
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "sukses delete"})
}

func parseIDFromPath(path, prefix string) (int, error) {
	idStr := strings.TrimPrefix(path, prefix)
	idStr = strings.TrimSuffix(idStr, "/")
	return strconv.Atoi(idStr)
}
