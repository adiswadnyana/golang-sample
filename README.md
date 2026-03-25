# Golang Sample API 📚

Project sederhana sebagai **bahan ajar** penggunaan Swagger (Swaggo) di Golang menggunakan framework **Fiber**.

## Stack Teknologi

| Komponen | Library |
|----------|---------|
| HTTP Framework | [Fiber v2](https://github.com/gofiber/fiber) |
| Swagger Generator | [Swaggo](https://github.com/swaggo/swag) |
| Swagger UI Middleware | [fiber-swagger](https://github.com/swaggo/fiber-swagger) |

## Fitur

- ✅ REST API CRUD untuk entitas **Buku**
- ✅ Data statis in-memory (tidak perlu database)
- ✅ Dokumentasi Swagger UI otomatis
- ✅ Logging request ke console

## Cara Menjalankan

### Prerequisite
- Go >= 1.21
- [swag CLI](https://github.com/swaggo/swag): `go install github.com/swaggo/swag/cmd/swag@latest`

### Langkah

```bash
# 1. Install dependencies
go mod tidy

# 2. Generate Swagger docs
swag init -g main.go --parseDependency --parseInternal

# 3. Jalankan server
go run main.go

# Atau gunakan Makefile (semua langkah sekaligus):
make dev
```

### Akses

| URL | Keterangan |
|-----|------------|
| `http://localhost:3000` | Redirect ke Swagger UI |
| `http://localhost:3000/swagger/index.html` | Swagger UI |
| `http://localhost:3000/api/v1/buku` | List semua buku |

## Endpoint API

| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | `/api/v1/buku` | List semua buku |
| GET | `/api/v1/buku/:id` | Detail buku by ID |
| POST | `/api/v1/buku` | Tambah buku baru |
| PUT | `/api/v1/buku/:id` | Update buku |
| DELETE | `/api/v1/buku/:id` | Hapus buku |

## Struktur Project

```
golang-sample/
├── main.go              # Entry point + Swagger general annotations
├── go.mod / go.sum
├── Makefile
├── docs/                # Auto-generated oleh `swag init`
├── models/
│   └── buku.go          # Struct dan data statis
├── handlers/
│   └── buku_handler.go  # Handler + Swaggo annotations
├── routes/
│   └── routes.go        # Konfigurasi routing
├── README.md
└── TUTORIAL.md          # Panduan lengkap step-by-step
```

## Tutorial Lengkap

Lihat **[TUTORIAL.md](./TUTORIAL.md)** untuk panduan step-by-step membangun project ini dari nol.
