package models

type Buku struct {
	ID        int    `json:"id" example:"1"`
	Judul     string `json:"judul" example:"Pemrograman Go untuk Pemula"`
	Pengarang string `json:"pengarang" example:"Budi Santoso"`
	Tahun     int    `json:"tahun" example:"2023"`
	Genre     string `json:"genre" example:"Teknologi"`
}

type CreateBukuRequest struct {
	Judul     string `json:"judul" example:"Belajar Docker"`
	Pengarang string `json:"pengarang" example:"Siti Aminah"`
	Tahun     int    `json:"tahun" example:"2024"`
	Genre     string `json:"genre" example:"DevOps"`
}

type UpdateBukuRequest struct {
	Judul     string `json:"judul" example:"Belajar Docker (Edisi Revisi)"`
	Pengarang string `json:"pengarang" example:"Siti Aminah"`
	Tahun     int    `json:"tahun" example:"2025"`
	Genre     string `json:"genre" example:"DevOps"`
}

type ErrorResponse struct {
	Message string `json:"message" example:"Buku tidak ditemukan"`
}

var DataBuku = []Buku{
	{ID: 1, Judul: "Pemrograman Go untuk Pemula", Pengarang: "Budi Santoso", Tahun: 2020, Genre: "Teknologi"},
	{ID: 2, Judul: "Arsitektur Microservices", Pengarang: "Dewi Rahayu", Tahun: 2021, Genre: "Teknologi"},
	{ID: 3, Judul: "Clean Code: Panduan Menulis Kode Bersih", Pengarang: "Robert C. Martin", Tahun: 2022, Genre: "Rekayasa Perangkat Lunak"},
	{ID: 4, Judul: "Belajar Docker & Kubernetes", Pengarang: "Ahmad Fauzi", Tahun: 2022, Genre: "DevOps"},
	{ID: 5, Judul: "Dasar-dasar REST API", Pengarang: "Rina Wulandari", Tahun: 2023, Genre: "Teknologi"},
}

var IDCounter = 6
