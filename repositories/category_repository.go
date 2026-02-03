// repositories: data access. Query DB / panggil external service, mapping hasil ke struct, tanpa logika bisnis.
package repositories

import (
	"database/sql"
	"errors"

	"kasir-api/models"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (repo *CategoryRepository) GetAll() ([]models.Category, error) {
	query := "SELECT id, name FROM categories"
	rows, err := repo.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.Category, 0)
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (repo *CategoryRepository) Create(c *models.Category) error {
	query := "INSERT INTO categories (name) VALUES ($1) RETURNING id"
	return repo.db.QueryRow(query, c.Name).Scan(&c.ID)
}

func (repo *CategoryRepository) GetByID(id int) (*models.Category, error) {
	query := "SELECT id, name FROM categories WHERE id = $1"
	var c models.Category
	err := repo.db.QueryRow(query, id).Scan(&c.ID, &c.Name)
	if err == sql.ErrNoRows {
		return nil, errors.New("kategori tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (repo *CategoryRepository) Update(c *models.Category) error {
	query := "UPDATE categories SET name = $1 WHERE id = $2"
	res, err := repo.db.Exec(query, c.Name, c.ID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("kategori tidak ditemukan")
	}
	return nil
}

func (repo *CategoryRepository) Delete(id int) error {
	query := "DELETE FROM categories WHERE id = $1"
	res, err := repo.db.Exec(query, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("kategori tidak ditemukan")
	}
	return nil
}
