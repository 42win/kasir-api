// services: business logic. Aturan/proses aplikasi, koordinasi repo, tanpa detail HTTP.

package services

import (
	"kasir-api/models"
	"kasir-api/repositories"
)

type ProductService struct {
	// service/koki berhubungan dengan repo/anak gudang untuk ambil/simpan data ke database
	repo *repositories.ProductRepository
}

// NewProductService ibarat manager yang menugaskan "anak gudang" (repo) ke "koki" (service),
// supaya koki bisa minta data/bahan kapan pun diperlukan.
func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) GetAll() ([]models.Product, error) {
	return s.repo.GetAll()
}

func (s *ProductService) Create(data *models.Product) error {
	return s.repo.Create(data)
}

func (s *ProductService) GetByID(id int) (*models.Product, error) {
	return s.repo.GetByID(id)
}

func (s *ProductService) Update(product *models.Product) error {
	return s.repo.Update(product)
}

func (s *ProductService) Delete(id int) error {
	return s.repo.Delete(id)
}
