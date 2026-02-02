package main

type Produk struct {
	ID    int    `json:"id"`
	Nama  string `json:"nama"`
	Harga int    `json:"harga"`
	Stok  int    `json:"stok"`
}

// data dummy (tetap global seperti sebelumnya)
var produk = []Produk{
	{ID: 1, Nama: "Indomie Goreng", Harga: 3500, Stok: 10},
	{ID: 2, Nama: "Vitacimin", Harga: 1000, Stok: 40},
	{ID: 3, Nama: "kecap", Harga: 1000, Stok: 10},
}

type Category struct {
	ID   int    `json:"id"`
	Nama string `json:"nama"`
}

var categories = []Category{
	{ID: 1, Nama: "Makanan"},
	{ID: 2, Nama: "Minuman"},
	{ID: 3, Nama: "Bumbu"},
}
