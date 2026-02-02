package services

import "kasir-api/repositories"

type ProductService struct {
	// service/koki berhubungan dengan repo/anak gudang untuk ambil/simpan data ke database
	repo *repositories.ProductRepository
}

// NewProductService ibarat manager yang menugaskan "anak gudang" (repo) ke "koki" (service),
// supaya koki bisa minta data/bahan kapan pun diperlukan.
func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}
