//	@title			Golang Sample API - Bahan Ajar Swagger
//	@version		1.0
//	@description	API sederhana untuk belajar Swagger (Swaggo) menggunakan Fiber. Data yang digunakan adalah data statis in-memory.
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	Dosen Pengampu
//	@contact.email	dosen@kampus.ac.id

//	@license.name	MIT
//	@license.url	https://opensource.org/licenses/MIT

//	@host		localhost:3000
//	@BasePath	/api/v1

//	@schemes	http

package main

import (
	"golang-sample/docs"
	"golang-sample/routes"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	swagger "github.com/swaggo/fiber-swagger"
)

func main() {
	// Konfigurasi info Swagger secara programatik (opsional, bisa juga pakai annotations di atas)
	docs.SwaggerInfo.Title = "Golang Sample API - Bahan Ajar Swagger"
	docs.SwaggerInfo.Description = "API sederhana untuk belajar Swagger (Swaggo) menggunakan Fiber"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:3000"
	docs.SwaggerInfo.BasePath = "/api/v1"
	docs.SwaggerInfo.Schemes = []string{"http"}

	// Inisialisasi Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Golang Sample API v1.0",
	})

	// Middleware logging request ke console
	app.Use(logger.New())

	// Route Swagger UI
	// Akses di: http://localhost:3000/swagger/index.html
	app.Get("/swagger/*", swagger.WrapHandler)

	// Setup semua route API
	routes.SetupRoutes(app)

	// Route default - redirect ke Swagger UI
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/swagger/index.html")
	})

	log.Println("🚀 Server berjalan di http://localhost:3000")
	log.Println("📖 Swagger UI: http://localhost:3000/swagger/index.html")

	// Jalankan server di port 3000
	log.Fatal(app.Listen(":3000"))
}
