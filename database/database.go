package database

import (
	"database/sql"
	"log"

	// psql lib, simbol '_' artinya kita tidak menggunakan lib. dicode hanya menggunakan magic nya (golang sensitive kalau tidak dipakai)
	_ "github.com/lib/pq"
)

func InitDB(connectionString string) (*sql.DB, error) {
	// Open database
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, err
	}

	// Test connection
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	// Set connection pool settings (optional tapi recommended)
	db.SetMaxOpenConns(25) //maks yg conn di allow (maks conn yg bisa terjadi dalam 1 waktu) -> analogi (jumlah pelayan di sediakan untuk melayani)
	db.SetMaxIdleConns(5)  //maks yg conn standby di waktu idle (agar tidak buat dari awal lagi conn db nya) -> analogi (jumlah pelayan yg stand by di waktu tidak ada pengunjung)

	log.Println("Database connected successfully")
	return db, nil
}
