package handlers

import (
	"golang-sample/models"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// GetAllBuku godoc
//
//	@Summary		Ambil semua data buku
//	@Description	Mengembalikan seluruh daftar buku yang tersimpan
//	@Tags			Buku
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		models.Buku
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/buku [get]
func GetAllBuku(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(models.DataBuku)
}

// GetBukuByID godoc
//
//	@Summary		Ambil buku berdasarkan ID
//	@Description	Mengembalikan detail satu buku berdasarkan ID
//	@Tags			Buku
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"ID Buku"
//	@Success		200	{object}	models.Buku
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Router			/buku/{id} [get]
func GetBukuByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Message: "ID tidak valid, harus berupa angka",
		})
	}

	for _, buku := range models.DataBuku {
		if buku.ID == id {
			return c.Status(fiber.StatusOK).JSON(buku)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
		Message: "Buku dengan ID tersebut tidak ditemukan",
	})
}

// CreateBuku godoc
//
//	@Summary		Tambah buku baru
//	@Description	Menambahkan data buku baru ke dalam sistem
//	@Tags			Buku
//	@Accept			json
//	@Produce		json
//	@Param			buku	body		models.CreateBukuRequest	true	"Data buku yang ingin ditambahkan"
//	@Success		201		{object}	models.Buku
//	@Failure		400		{object}	models.ErrorResponse
//	@Router			/buku [post]
func CreateBuku(c *fiber.Ctx) error {
	var req models.CreateBukuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Message: "Request body tidak valid: " + err.Error(),
		})
	}

	if req.Judul == "" || req.Pengarang == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Message: "Field 'judul' dan 'pengarang' wajib diisi",
		})
	}

	newBuku := models.Buku{
		ID:        models.IDCounter,
		Judul:     req.Judul,
		Pengarang: req.Pengarang,
		Tahun:     req.Tahun,
		Genre:     req.Genre,
	}
	models.IDCounter++
	models.DataBuku = append(models.DataBuku, newBuku)

	return c.Status(fiber.StatusCreated).JSON(newBuku)
}

// UpdateBuku godoc
//
//	@Summary		Update data buku
//	@Description	Mengubah data buku yang sudah ada berdasarkan ID
//	@Tags			Buku
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int							true	"ID Buku"
//	@Param			buku	body		models.UpdateBukuRequest	true	"Data buku yang ingin diupdate"
//	@Success		200		{object}	models.Buku
//	@Failure		400		{object}	models.ErrorResponse
//	@Failure		404		{object}	models.ErrorResponse
//	@Router			/buku/{id} [put]
func UpdateBuku(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Message: "ID tidak valid, harus berupa angka",
		})
	}

	var req models.UpdateBukuRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Message: "Request body tidak valid: " + err.Error(),
		})
	}

	for i, buku := range models.DataBuku {
		if buku.ID == id {
			if req.Judul != "" {
				models.DataBuku[i].Judul = req.Judul
			}
			if req.Pengarang != "" {
				models.DataBuku[i].Pengarang = req.Pengarang
			}
			if req.Tahun != 0 {
				models.DataBuku[i].Tahun = req.Tahun
			}
			if req.Genre != "" {
				models.DataBuku[i].Genre = req.Genre
			}
			return c.Status(fiber.StatusOK).JSON(models.DataBuku[i])
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
		Message: "Buku dengan ID tersebut tidak ditemukan",
	})
}

// DeleteBuku godoc
//
//	@Summary		Hapus buku
//	@Description	Menghapus data buku berdasarkan ID
//	@Tags			Buku
//	@Accept			json
//	@Produce		json
//	@Param			id	path		int	true	"ID Buku"
//	@Success		200	{object}	map[string]string
//	@Failure		400	{object}	models.ErrorResponse
//	@Failure		404	{object}	models.ErrorResponse
//	@Router			/buku/{id} [delete]
func DeleteBuku(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Message: "ID tidak valid, harus berupa angka",
		})
	}

	for i, buku := range models.DataBuku {
		if buku.ID == id {
			models.DataBuku = append(models.DataBuku[:i], models.DataBuku[i+1:]...)
			return c.Status(fiber.StatusOK).JSON(fiber.Map{
				"message": "Buku berhasil dihapus",
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{
		Message: "Buku dengan ID tersebut tidak ditemukan",
	})
}
