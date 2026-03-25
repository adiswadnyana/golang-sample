package routes

import (
	"golang-sample/handlers"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes mendaftarkan semua route API ke Fiber app.
func SetupRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	buku := api.Group("/buku")
	buku.Get("/", handlers.GetAllBuku)
	buku.Get("/:id", handlers.GetBukuByID)
	buku.Post("/", handlers.CreateBuku)
	buku.Put("/:id", handlers.UpdateBuku)
	buku.Delete("/:id", handlers.DeleteBuku)
}
