package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"invilab/internal/handler"
	"invilab/internal/middleware"
)

// Setup mendaftarkan semua route API.
func Setup(app *fiber.App, db *gorm.DB, jwtSecret string) {
	kategori := handler.NewKategoriHandler(db)
	barang := handler.NewBarangHandler(db)
	peminjaman := handler.NewPeminjamanHandler(db)
	auth := handler.NewAuthHandler(db, jwtSecret)

	api := app.Group("/api")

	// Status API.
	api.Get("/status", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "InviLab API berjalan.",
		})
	})

	// Autentikasi.
	authRoute := api.Group("/auth")
	authRoute.Post("/register", auth.Register)
	authRoute.Post("/login", auth.Login)
	authRoute.Get("/profile", middleware.Auth(jwtSecret), auth.Profile)
	authRoute.Post("/logout", middleware.Auth(jwtSecret), auth.Logout)

	// Kategori: baca boleh semua role (wajib login), tulis hanya admin.
	k := api.Group("/kategori", middleware.Auth(jwtSecret))
	k.Get("/", kategori.List)
	k.Get("/:id", kategori.Detail)
	k.Post("/", middleware.HanyaAdmin(), kategori.Create)
	k.Put("/:id", middleware.HanyaAdmin(), kategori.Update)
	k.Delete("/:id", middleware.HanyaAdmin(), kategori.Delete)

	// Barang.
	b := api.Group("/barang")
	b.Get("/", barang.List)
	b.Get("/:id", barang.Detail)
	b.Post("/", middleware.Auth(jwtSecret), middleware.HanyaAdmin(), barang.Create)
	b.Put("/:id", middleware.Auth(jwtSecret), middleware.HanyaAdmin(), barang.Update)
	b.Delete("/:id", middleware.Auth(jwtSecret), middleware.HanyaAdmin(), barang.Delete)

	// Peminjaman.
	p := api.Group("/peminjaman", middleware.Auth(jwtSecret))
	p.Get("/", peminjaman.List)
	p.Get("/:id", peminjaman.Detail)
	p.Post("/", peminjaman.Create)
	p.Put("/:id", middleware.HanyaAdmin(), peminjaman.Update)
	p.Delete("/:id", middleware.HanyaAdmin(), peminjaman.Delete)
}
