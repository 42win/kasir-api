package repositories

import "database/sql"

// komunikasi :
// - database
// - third-party
// - eksternal

// Repository = "anak gudang/staff stok":
// tugasnya ambil/simpan data ke database (atau API eksternal), bukan mikir logika bisnis.
type ProductRepository struct {
	db *sql.DB
}

// NewProductRepository ibarat manager yang menugaskan akses "gudang" (db) ke anak gudang,
// supaya dia bisa ambil/nyimpen data produk.
func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}
