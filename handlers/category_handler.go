// handlers: HTTP layer (controller). Parse request, validasi ringan, panggil service, kirim response.
package handlers

import (
	"encoding/json"
	"net/http"

	"kasir-api/models"
	"kasir-api/services"
)

type CategoryHandler struct {
	service *services.CategoryService
}

func NewCategoryHandler(service *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// HandleCategories godoc
// @Summary      Ambil semua kategori / tambah kategori
// @Description  GET untuk list kategori, POST untuk tambah kategori
// @Tags         categories
// @Accept       json
// @Produce      json
// @Success      200  {array}   models.Category
// @Success      201  {object}  models.Category
// @Failure      400  {string}  string
// @Failure      405  {string}  string
// @Router       /api/categories [get]
// @Router       /api/categories [post]
func (h *CategoryHandler) HandleCategories(w http.ResponseWriter, r *http.Request) {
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
// @Summary      Ambil semua kategori
// @Tags         categories
// @Produce      json
// @Success      200  {array}   models.Category
// @Failure      500  {string}  string
// @Router       /api/categories [get]
func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// Create godoc
// @Summary      Tambah kategori
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        body  body      models.Category  true  "Kategori baru"
// @Success      201   {object}  models.Category
// @Failure      400   {string}  string
// @Failure      500   {string}  string
// @Router       /api/categories [post]
func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var c models.Category
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.service.Create(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(c)
}

// HandleCategoryByID godoc
// @Summary      Ambil / update / hapus kategori berdasarkan ID
// @Description  GET untuk detail, PUT untuk update, DELETE untuk hapus
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id    path      int               true  "Category ID"
// @Param        body  body      models.Category   false "Data kategori (untuk PUT)"
// @Success      200   {object}  models.Category
// @Failure      400   {string}  string
// @Failure      404   {string}  string
// @Failure      405   {string}  string
// @Router       /api/categories/{id} [get]
// @Router       /api/categories/{id} [put]
// @Router       /api/categories/{id} [delete]
func (h *CategoryHandler) HandleCategoryByID(w http.ResponseWriter, r *http.Request) {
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
// @Summary      Ambil detail satu kategori
// @Tags         categories
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  models.Category
// @Failure      400  {string}  string
// @Failure      404  {string}  string
// @Router       /api/categories/{id} [get]
func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.URL.Path, "/api/categories/")
	if err != nil {
		http.Error(w, "Invalid Category ID", http.StatusBadRequest)
		return
	}

	c, err := h.service.GetByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(c)
}

// Update godoc
// @Summary      Update kategori
// @Tags         categories
// @Accept       json
// @Produce      json
// @Param        id    path      int             true  "Category ID"
// @Param        body  body      models.Category true  "Data kategori"
// @Success      200   {object}  models.Category
// @Failure      400   {string}  string
// @Failure      404   {string}  string
// @Router       /api/categories/{id} [put]
func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.URL.Path, "/api/categories/")
	if err != nil {
		http.Error(w, "Invalid Category ID", http.StatusBadRequest)
		return
	}

	var c models.Category
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	c.ID = id

	if err := h.service.Update(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(c)
}

// Delete godoc
// @Summary      Hapus kategori
// @Tags         categories
// @Produce      json
// @Param        id   path      int  true  "Category ID"
// @Success      200  {object}  map[string]string
// @Failure      400  {string}  string
// @Failure      500  {string}  string
// @Router       /api/categories/{id} [delete]
func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.URL.Path, "/api/categories/")
	if err != nil {
		http.Error(w, "Invalid Category ID", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "sukses delete"})
}
