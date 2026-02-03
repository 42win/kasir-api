# Kasir API (Go)

Simple REST API untuk latihan CRUD **Produk** dan **Kategori** menggunakan Go (`net/http`) + dokumentasi **OpenAPI/Swagger**.

## Fitur
- CRUD Produk (`/api/produk`)
- CRUD Kategori (`/api/categories`)
- Health check (`/health`)
- Swagger UI (`/swagger/index.html`)

---

## Tech Stack
- Go (net/http)
- Swagger/OpenAPI: swaggo (`swag`, `http-swagger`)

---

## Struktur Project (sederhana)
Contoh pemisahan file:
- `main.go` → start server
- `routes.go` → register routes + swagger route
- `models.go` → struct model + data dummy (in-memory)
- `handler_produk.go` → handler produk
- `handlers_category.go` → handler kategori
- `docs/` → hasil generate `swag init` (swagger.json/yaml/docs.go)

---

## Menjalankan di Lokal

### 1) Install dependency
```bash
go mod tidy
```

### 2) Run server
Default port: `9090`
```bash
go run .
```

Atau set port:
```bash
PORT=8080 go run .
```

### 3) Cek health
```bash
curl http://localhost:9090/health
```

---

## Swagger / OpenAPI

### Akses Swagger UI
Buka di browser:
- `http://localhost:9090/swagger/index.html`

### Generate docs (lokal)
Jika belum install `swag`:
```bash
go install github.com/swaggo/swag/cmd/swag@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

Generate:
```bash
swag init
#swag init -g main.go --parseDependency --parseInternal
```

Hasilnya akan membuat folder:
- `docs/docs.go`
- `docs/swagger.json`
- `docs/swagger.yaml`

> Untuk deploy, kamu bisa:
> - **Opsi 1:** commit folder `docs/` ke repo  
> - **Opsi 2:** generate otomatis saat build (lihat bagian Zeabur)

---

## API Endpoints

### Produk
- **GET** `/api/produk` → ambil semua produk
- **POST** `/api/produk` → tambah produk
- **GET** `/api/produk/{id}` → detail produk
- **PUT** `/api/produk/{id}` → update produk
- **DELETE** `/api/produk/{id}` → hapus produk

**Contoh POST produk**
```bash
curl -X POST http://localhost:9090/api/produk \
  -H "Content-Type: application/json" \
  -d '{"nama":"Keyboard","harga":150000,"stok":10}'
```

### Categories
- **GET** `/api/categories` → ambil semua kategori
- **POST** `/api/categories` → tambah kategori
- **GET** `/api/categories/{id}` → detail kategori
- **PUT** `/api/categories/{id}` → update kategori
- **DELETE** `/api/categories/{id}` → hapus kategori

**Contoh POST kategori**
```bash
curl -X POST http://localhost:9090/api/categories \
  -H "Content-Type: application/json" \
  -d '{"nama":"Elektronik"}'
```

---

## Deploy ke Zeabur

### Penting: Port
Aplikasi membaca port dari env `PORT` dan bind ke:
- `0.0.0.0:$PORT`

### Swagger di Zeabur
Zeabur **tidak otomatis** menjalankan `swag init` kecuali kamu set.

#### Opsi 1 (paling simpel): commit folder `docs/`
1. Jalankan `swag init` di lokal
2. Commit & push folder `docs/`
3. Deploy Zeabur

#### Opsi 2: generate otomatis saat build (Zeabur)
Tambahkan variable di Zeabur:
- Key: `ZBPACK_BUILD_COMMAND`
- Value:
```bash
go install github.com/swaggo/swag/cmd/swag@latest && $(go env GOPATH)/bin/swag init -g main.go
```

Setelah deploy, akses:
- `https://<domain-zeabur>/swagger/index.html`

---

## Catatan
- Data saat ini disimpan di memory (slice global), jadi akan reset ketika service restart.
- Cocok untuk latihan belajar REST API, routing, dan dokumentasi Swagger.

---

