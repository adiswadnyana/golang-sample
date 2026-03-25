# 📘 Tutorial: Membangun REST API dengan Golang, Fiber, dan Swagger (Swaggo)

> **Tujuan Pembelajaran:** Mahasiswa mampu membuat REST API sederhana menggunakan Golang dan framework Fiber, serta mendokumentasikan API tersebut secara otomatis menggunakan Swaggo (integrasi Swagger UI).

---

## Apa itu Golang?

**Go** (sering disebut **Golang**) adalah bahasa pemrograman **open-source** yang dikembangkan oleh Google dan dirilis pertama kali pada tahun 2009. Go dirancang untuk menjadi sederhana, efisien, dan modern — cocok untuk membangun sistem yang membutuhkan performa tinggi seperti web server, microservices, dan tools CLI.

### Karakteristik Utama Go

| Fitur | Penjelasan |
|-------|------------|
| **Compiled** | Kode Go dikompilasi langsung menjadi binary — tidak butuh runtime seperti JVM atau interpreter |
| **Statically Typed** | Tipe data diperiksa saat kompilasi, mengurangi bug saat runtime |
| **Garbage Collected** | Manajemen memori otomatis, tidak perlu alokasi/dealokasi manual |
| **Concurrency Native** | Built-in goroutine dan channel untuk pemrosesan paralel yang mudah |
| **Fast Compilation** | Waktu kompilasi sangat cepat dibanding bahasa lain |
| **Simple Syntax** | Sintaks minimalis dan mudah dipelajari |

### Mengapa Go Populer untuk Backend & API?

- **Performa tinggi** — mendekati C/C++, jauh di atas Python/Ruby
- **Single binary** — hasil kompilasi adalah 1 file binary, mudah di-deploy ke server mana pun
- **Standard library lengkap** — sudah tersedia paket `net/http`, JSON encoding, dsb. tanpa install tambahan
- **Ekosistem library** — dikelola dengan `go modules`, mudah install dan versioning
- **Dipakai di industri** — Google, Uber, Dropbox, Docker, Cloudflare semuanya memakai Go di production

### Go vs Bahasa Lain (Konteks API)

| Aspek | Go | Python | Node.js | Java |
|-------|----|--------|---------|------|
| Performa | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| Kemudahan Belajar | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐ |
| Concurrency | ⭐⭐⭐⭐⭐ | ⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ |
| Kemudahan Deploy | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐ |

---

## Apa itu Swagger / API Documentation?

### Masalah Tanpa Dokumentasi API

Bayangkan Anda membuat API dan rekan tim bertanya:
- *"Endpoint apa saja yang ada?"*
- *"Apa isi request body untuk POST /buku?"*
- *"Status code apa yang dikembalikan jika data tidak ditemukan?"*

Tanpa dokumentasi yang baik, setiap pertanyaan harus dijawab dengan membaca kode satu per satu — **tidak efisien dan rawan miskomunikasi**.

### Swagger: Standar Dokumentasi API Modern

**Swagger** (sekarang dikenal sebagai **OpenAPI Specification**) adalah standar industri untuk mendeskripsikan REST API secara terstruktur. Swagger menghasilkan:

```
  Kode Go + Annotations
          │
          ▼
    swag init (CLI)
          │
          ▼
   docs/ (JSON/YAML)
          │
          ▼
   Swagger UI (Browser)
   ┌──────────────────────────────┐
   │ GET    /buku   Ambil semua  │
   │ POST   /buku   Tambah baru  │
   │ GET    /buku/{id}  Detail   │
   │ PUT    /buku/{id}  Update   │
   │ DELETE /buku/{id}  Hapus    │
   └──────────────────────────────┘
      ↑ Bisa langsung dicoba dari browser!
```

### Tampilan Warna di Swagger UI

| Warna | Method | Fungsi |
|-------|--------|--------|
| 🟦 Biru | `GET` | Mengambil data |
| 🟩 Hijau | `POST` | Membuat data baru |
| 🟧 Oranye | `PUT` | Mengupdate data |
| 🟥 Merah | `DELETE` | Menghapus data |

### Komponen Swagger

| Komponen | Penjelasan |
|----------|------------|
| **OpenAPI Spec** | Standar format dokumentasi API dalam JSON/YAML |
| **Swagger UI** | Halaman web interaktif yang membaca spec dan menampilkannya |
| **Swaggo** | Library Go untuk generate OpenAPI spec dari komentar kode |
| **swag CLI** | Tool command-line untuk menjalankan proses generate |
| **fiber-swagger** | Middleware Fiber untuk menyajikan Swagger UI dari server Go |

### Manfaat Swagger untuk Kolaborasi

| Pihak | Manfaat |
|-------|---------|
| **Frontend Developer** | Tahu format request/response tanpa tanya backend |
| **Backend Developer** | Dokumentasi otomatis sinkron dengan kode |
| **Tester / QA** | Test endpoint langsung dari browser tanpa Postman |
| **Mahasiswa** | Belajar desain API dengan contoh nyata yang interaktif |

> 💡 **Intinya:** Swagger mengubah komentar di kode Anda menjadi halaman dokumentasi API yang interaktif dan selalu up-to-date secara otomatis.

---

## Daftar Isi

1. [Persiapan Tools](#1-persiapan-tools)
2. [Inisialisasi Project Golang](#2-inisialisasi-project-golang)
3. [Install Dependencies](#3-install-dependencies)
4. [Memahami Struktur Project](#4-memahami-struktur-project)
5. [Membuat Model Data](#5-membuat-model-data)
6. [Membuat Handler (Controller)](#6-membuat-handler-controller)
7. [Membuat Routes](#7-membuat-routes)
8. [Menulis Swaggo Annotations](#8-menulis-swaggo-annotations)
9. [Konfigurasi main.go](#9-konfigurasi-maingo)
10. [Generate Dokumentasi Swagger](#10-generate-dokumentasi-swagger)
11. [Menjalankan Server & Uji Coba](#11-menjalankan-server--uji-coba)
12. [Rangkuman Annotations Swaggo](#12-rangkuman-annotations-swaggo)

---

## 1. Persiapan Tools

Sebelum memulai, pastikan tools berikut sudah terinstall di komputer Anda.

### a. Install Golang

Download dan install dari halaman resmi: [https://go.dev/dl/](https://go.dev/dl/)

Verifikasi instalasi:
```bash
go version
# Output: go version go1.21.x ...
```

### b. Install Swag CLI

`swag` adalah tool command-line untuk men-generate dokumentasi Swagger dari komentar (annotations) di kode Go.

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Verifikasi instalasi:
```bash
swag --version
# Output: swag version vX.X.X
```

> **Catatan:** Pastikan `$GOPATH/bin` atau `$HOME/go/bin` sudah ada di dalam `$PATH` agar perintah `swag` bisa dikenali.
>
> Tambahkan ke `~/.zshrc` atau `~/.bashrc`:
> ```bash
> export PATH=$PATH:$HOME/go/bin
> ```

---

## 2. Inisialisasi Project Golang

Buat folder untuk project dan inisialisasi Go Module.

```bash
# Buat folder project
mkdir golang-sample
cd golang-sample

# Inisialisasi Go Module
# Format: go mod init <nama-module>
go mod init golang-sample
```

Perintah ini akan membuat file `go.mod` yang berfungsi seperti `package.json` di Node.js — mendaftarkan nama module dan semua dependency yang digunakan.

**Isi `go.mod` setelah diinisialisasi:**
```
module golang-sample

go 1.21
```

---

## 3. Install Dependencies

Project ini membutuhkan 3 package utama:

| Package | Fungsi |
|---------|--------|
| `github.com/gofiber/fiber/v2` | HTTP web framework (seperti Express.js) |
| `github.com/swaggo/swag` | Library inti Swaggo |
| `github.com/swaggo/fiber-swagger` | Middleware untuk serve Swagger UI di Fiber |

Install semua sekaligus:
```bash
go get github.com/gofiber/fiber/v2
go get github.com/swaggo/swag
go get github.com/swaggo/fiber-swagger
```

Atau, jika mengambil dari project yang sudah ada, selesaikan dengan:
```bash
go mod tidy
```

Perintah `go mod tidy` akan:
- Mendownload semua dependency yang belum ada
- Menghapus dependency yang tidak dipakai
- Mengupdate `go.sum` (file lock untuk versi dependency)

---

## 4. Memahami Struktur Project

Sebelum membuat kode, pahami dulu struktur folder yang akan kita buat:

```
golang-sample/
├── main.go              ← Entry point aplikasi + Swagger global annotations
├── go.mod               ← Daftar dependency (auto-managed)
├── go.sum               ← Hash lock untuk dependency (auto-generated)
├── Makefile             ← Shortcut commands
├── docs/                ← AUTO-GENERATED oleh `swag init` — JANGAN EDIT MANUAL
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── models/
│   └── buku.go          ← Definisi struct data
├── handlers/
│   └── buku_handler.go  ← Logic handler tiap endpoint + Swaggo annotations
└── routes/
    └── routes.go        ← Pendaftaran semua route
```

**Prinsip Separation of Concerns:**
- `models/` → Struktur data (apa datanya?)
- `handlers/` → Logika bisnis (apa yang dilakukan?)
- `routes/` → Pemetaan URL ke handler (siapa yang menangani?)
- `main.go` → Setup dan jalankan semua komponen

---

## 5. Membuat Model Data

Buat file `models/buku.go`. Model adalah blueprint dari data yang akan kita olah.

```go
package models

// Buku merepresentasikan entitas buku dalam sistem.
type Buku struct {
    ID        int    `json:"id"        example:"1"`
    Judul     string `json:"judul"     example:"Pemrograman Go untuk Pemula"`
    Pengarang string `json:"pengarang" example:"Budi Santoso"`
    Tahun     int    `json:"tahun"     example:"2023"`
    Genre     string `json:"genre"     example:"Teknologi"`
}

// CreateBukuRequest adalah request body untuk membuat buku baru.
type CreateBukuRequest struct {
    Judul     string `json:"judul"     example:"Belajar Docker"`
    Pengarang string `json:"pengarang" example:"Siti Aminah"`
    Tahun     int    `json:"tahun"     example:"2024"`
    Genre     string `json:"genre"     example:"DevOps"`
}

// ErrorResponse adalah struktur untuk response error.
type ErrorResponse struct {
    Message string `json:"message" example:"Buku tidak ditemukan"`
}

// DataBuku adalah data statis yang digunakan sebagai "database" sederhana.
var DataBuku = []Buku{
    {ID: 1, Judul: "Pemrograman Go untuk Pemula", Pengarang: "Budi Santoso", Tahun: 2020, Genre: "Teknologi"},
    {ID: 2, Judul: "Arsitektur Microservices", Pengarang: "Dewi Rahayu", Tahun: 2021, Genre: "Teknologi"},
    // ... dst
}
```

### Penjelasan Struct Tags

- `json:"id"` → Nama field saat di-serialize menjadi JSON
- `example:"1"` → Nilai contoh yang akan muncul di Swagger UI

---

## 6. Membuat Handler (Controller)

Buat file `handlers/buku_handler.go`. Handler adalah fungsi yang menangani HTTP request dan mengembalikan response.

### Contoh Handler GET All

```go
package handlers

import (
    "golang-sample/models"
    "github.com/gofiber/fiber/v2"
)

func GetAllBuku(c *fiber.Ctx) error {
    return c.Status(fiber.StatusOK).JSON(models.DataBuku)
}
```

### Contoh Handler GET by ID

```go
func GetBukuByID(c *fiber.Ctx) error {
    idParam := c.Params("id")                 // Ambil parameter dari URL
    id, err := strconv.Atoi(idParam)          // Konversi string ke int
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
            Message: "ID tidak valid",
        })
    }

    for _, buku := range models.DataBuku {
        if buku.ID == id {
            return c.Status(fiber.StatusOK).JSON(buku)
        }
    }

    return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
        Message: "Buku tidak ditemukan",
    })
}
```

**Pola umum Handler Fiber:**
1. Ambil input (dari `c.Params()`, `c.Body()`, `c.Query()`)
2. Validasi input
3. Proses data
4. Kembalikan response dengan `c.Status(...).JSON(...)`

---

## 7. Membuat Routes

Buat file `routes/routes.go` untuk mendaftarkan semua endpoint:

```go
package routes

import (
    "golang-sample/handlers"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    // Buat group dengan prefix /api/v1
    api := app.Group("/api/v1")

    // Sub-group untuk resource buku
    buku := api.Group("/buku")
    buku.Get("/", handlers.GetAllBuku)       // GET  /api/v1/buku
    buku.Get("/:id", handlers.GetBukuByID)   // GET  /api/v1/buku/:id
    buku.Post("/", handlers.CreateBuku)      // POST /api/v1/buku
    buku.Put("/:id", handlers.UpdateBuku)    // PUT  /api/v1/buku/:id
    buku.Delete("/:id", handlers.DeleteBuku) // DELETE /api/v1/buku/:id
}
```

**Tips:** Gunakan grouping (`app.Group`) untuk mengorganisir route dengan prefix yang sama. Ini membuat kode lebih rapi dan mudah di-maintain.

---

## 8. Menulis Swaggo Annotations

> ⭐ **Ini adalah inti dari tutorial ini!**

Swaggo membaca komentar khusus (disebut **annotations**) yang ditulis tepat di atas fungsi handler, lalu otomatis menghasilkan dokumentasi Swagger.

### Format Dasar Annotations

```go
// NamaFungsi godoc
//
//  @Summary     [Judul singkat endpoint]
//  @Description [Deskripsi lengkap]
//  @Tags        [Grup/kategori endpoint]
//  @Accept      json
//  @Produce     json
//  @Param       [nama] [lokasi] [tipe] [wajib?] "[deskripsi]"
//  @Success     [kode] {[format]} [tipe data]
//  @Failure     [kode] {[format]} [tipe data]
//  @Router      /path [method]
func NamaFungsi(c *fiber.Ctx) error { ... }
```

### Contoh Lengkap GET All

```go
// GetAllBuku godoc
//
//  @Summary     Ambil semua data buku
//  @Description Mengembalikan seluruh daftar buku yang tersimpan
//  @Tags        Buku
//  @Accept      json
//  @Produce     json
//  @Success     200  {array}   models.Buku
//  @Failure     500  {object}  models.ErrorResponse
//  @Router      /buku [get]
func GetAllBuku(c *fiber.Ctx) error { ... }
```

### Contoh Lengkap GET by ID (dengan Path Parameter)

```go
// GetBukuByID godoc
//
//  @Summary     Ambil buku berdasarkan ID
//  @Description Mengembalikan detail satu buku berdasarkan ID
//  @Tags        Buku
//  @Accept      json
//  @Produce     json
//  @Param       id   path      int  true  "ID Buku"
//  @Success     200  {object}  models.Buku
//  @Failure     400  {object}  models.ErrorResponse
//  @Failure     404  {object}  models.ErrorResponse
//  @Router      /buku/{id} [get]
func GetBukuByID(c *fiber.Ctx) error { ... }
```

### Contoh Lengkap POST (dengan Request Body)

```go
// CreateBuku godoc
//
//  @Summary     Tambah buku baru
//  @Description Menambahkan data buku baru ke dalam sistem
//  @Tags        Buku
//  @Accept      json
//  @Produce     json
//  @Param       buku  body      models.CreateBukuRequest  true  "Data buku"
//  @Success     201   {object}  models.Buku
//  @Failure     400   {object}  models.ErrorResponse
//  @Router      /buku [post]
func CreateBuku(c *fiber.Ctx) error { ... }
```

### Tabel Referensi `@Param`

```
@Param [nama] [lokasi] [tipe] [wajib?] "[deskripsi]"
```

| Lokasi | Keterangan | Contoh |
|--------|------------|--------|
| `path` | Parameter di URL path | `/buku/{id}` |
| `query` | Parameter di query string | `/buku?page=1` |
| `body` | Request body (JSON) | POST/PUT data |
| `header` | Dari HTTP header | `Authorization` |

---

## 9. Konfigurasi main.go

`main.go` harus berisi **General API Annotations** di bagian atas file (sebelum `package main`):

```go
// @title          Golang Sample API - Bahan Ajar Swagger
// @version        1.0
// @description    API sederhana untuk belajar Swagger dengan Fiber
// @host           localhost:3000
// @BasePath       /api/v1
// @schemes        http

package main

import (
    "golang-sample/docs"    // ← PENTING: import hasil generate swaggo
    "golang-sample/routes"

    "github.com/gofiber/fiber/v2"
    swagger "github.com/swaggo/fiber-swagger"
)

func main() {
    app := fiber.New()

    // Daftarkan route Swagger UI
    // Setelah ini, buka: http://localhost:3000/swagger/index.html
    app.Get("/swagger/*", swagger.WrapHandler)

    // Setup routes API
    routes.SetupRoutes(app)

    app.Listen(":3000")
}
```

> **Penting:** Import `golang-sample/docs` wajib ada agar Swagger UI bisa menemukan data dokumentasi yang sudah di-generate.

---

## 10. Generate Dokumentasi Swagger

Setelah semua kode dan annotations selesai ditulis, jalankan:

```bash
swag init -g main.go --parseDependency --parseInternal
```

**Penjelasan flag:**
- `-g main.go` → File utama yang berisi general annotations
- `--parseDependency` → Ikutkan parsing dari package dependency
- `--parseInternal` → Ikutkan parsing dari package internal (models, handlers, dll.)

### Output

Setelah berhasil, folder `docs/` akan ter-generate otomatis:
```
docs/
├── docs.go         ← Dokumentasi dalam format Go code
├── swagger.json    ← Dokumentasi dalam format JSON
└── swagger.yaml    ← Dokumentasi dalam format YAML
```

> ⚠️ **Jangan edit file di folder `docs/` secara manual!**  
> Semua perubahan di `docs/` harus dilakukan melalui annotations, lalu jalankan `swag init` kembali.

### Kapan Harus Jalankan `swag init` Kembali?

Setiap kali Anda:
- Menambah endpoint baru
- Mengubah annotations yang sudah ada
- Mengubah struct yang digunakan sebagai request/response

---

## 11. Menjalankan Server & Uji Coba

### Menjalankan Server

```bash
go run main.go
```

Output di terminal:
```
🚀 Server berjalan di http://localhost:3000
📖 Swagger UI: http://localhost:3000/swagger/index.html
```

### Menggunakan Makefile

```bash
make swag   # Hanya generate docs
make run    # Hanya jalankan server
make dev    # Generate docs + jalankan server (recommended)
```

### Akses Swagger UI

Buka browser dan kunjungi:
```
http://localhost:3000/swagger/index.html
```

Anda akan melihat tampilan seperti ini:

```
╔═══════════════════════════════════════════════════╗
║  Golang Sample API - Bahan Ajar Swagger  v1.0     ║
║  API sederhana untuk belajar Swagger dengan Fiber  ║
╠═══════════════════════════════════════════════════╣
║  Buku                                              ║
║  ┌──────────────────────────────────────────────┐  ║
║  │ GET    /buku        Ambil semua data buku    │  ║
║  │ GET    /buku/{id}   Ambil buku berdasarkan ID│  ║
║  │ POST   /buku        Tambah buku baru         │  ║
║  │ PUT    /buku/{id}   Update data buku         │  ║
║  │ DELETE /buku/{id}   Hapus buku               │  ║
║  └──────────────────────────────────────────────┘  ║
╚═══════════════════════════════════════════════════╝
```

### Cara Test Endpoint di Swagger UI

1. Klik nama endpoint (misal: **GET /buku**)
2. Klik tombol **"Try it out"**
3. Isi parameter yang diperlukan (jika ada)
4. Klik tombol **"Execute"**
5. Lihat response di bawah

---

## 12. Rangkuman Annotations Swaggo

### General Annotations (di `main.go`, sebelum `package main`)

| Annotation | Fungsi | Contoh |
|------------|--------|--------|
| `@title` | Judul API | `@title Golang Sample API` |
| `@version` | Versi API | `@version 1.0` |
| `@description` | Deskripsi API | `@description API sederhana` |
| `@host` | Host server | `@host localhost:3000` |
| `@BasePath` | Base URL untuk semua endpoint | `@BasePath /api/v1` |
| `@schemes` | Protokol yang didukung | `@schemes http https` |

### Handler Annotations (di atas setiap fungsi handler)

| Annotation | Fungsi | Contoh |
|------------|--------|--------|
| `@Summary` | Judul singkat endpoint | `@Summary Ambil semua buku` |
| `@Description` | Deskripsi panjang | `@Description Mengembalikan list` |
| `@Tags` | Pengelompokan endpoint | `@Tags Buku` |
| `@Accept` | Format input yang diterima | `@Accept json` |
| `@Produce` | Format output yang dihasilkan | `@Produce json` |
| `@Param` | Definisi parameter | `@Param id path int true "ID"` |
| `@Success` | Definisi response sukses | `@Success 200 {object} models.Buku` |
| `@Failure` | Definisi response error | `@Failure 404 {object} models.ErrorResponse` |
| `@Router` | Path dan method HTTP | `@Router /buku/{id} [get]` |

### Format Response Types

| Format | Digunakan untuk |
|--------|----------------|
| `{object} TypeName` | Response adalah satu objek |
| `{array} TypeName` | Response adalah array/list |
| `{string}` | Response adalah string |
| `{integer}` | Response adalah angka |

---

## Alur Kerja Lengkap (Summary)

```
                    ┌─────────────────────────────────────┐
                    │         ALUR PENGEMBANGAN            │
                    └─────────────────────────────────────┘

  1. go mod init           → Inisialisasi project
       │
  2. go get ...            → Install dependencies
       │
  3. Tulis kode            → models/ + handlers/ + routes/ + main.go
       │
  4. Tulis annotations     → Komentar @Swaggo di handler & main.go
       │
  5. swag init             → Generate folder docs/ secara otomatis
       │
  6. go run main.go        → Jalankan server
       │
  7. Buka browser          → http://localhost:3000/swagger/index.html
       │
  8. (Update kode?)        → Kembali ke langkah 4 → swag init → run
```

---

> 💡 **Tips untuk Mahasiswa:**
> - Selalu jalankan `swag init` setiap kali mengubah annotations
> - Gunakan `make dev` agar tidak lupa generate docs sebelum run
> - Perhatikan bahwa folder `docs/` di-generate otomatis — jangan diedit manual
> - Field `example` pada struct tag sangat membantu tampilan Swagger UI menjadi lebih informatif

---

*Tutorial ini dibuat sebagai bahan ajar penggunaan Swagger (Swaggo) di Golang — Semester Genap 2025/2026*
