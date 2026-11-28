package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"invilab/internal/handler"
	"invilab/internal/middleware"
)

// Setup mendaftarkan semua route API.
// Urutan middleware penting: pengecekan role ditulis SEBELUM handler,
// karena Fiber v3 menjalankan handler sesuai urutan penulisan.
func Setup(app *fiber.App, db *gorm.DB, jwtSecret string) {
	kategori := handler.NewKategoriHandler(db)
	barang := handler.NewBarangHandler(db)
	peminjaman := handler.NewPeminjamanHandler(db)
	auth := handler.NewAuthHandler(db, jwtSecret)

	lindungi := middleware.Auth(jwtSecret)
	admin := middleware.HanyaAdmin()

	api := app.Group("/api")

	// Status API.
	api.Get("/status", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "InviLab API berjalan.",
		})
	})

	// Autentikasi: register & login publik; profile & logout wajib login.
	authRoute := api.Group("/auth")
	authRoute.Post("/register", auth.Register)
	authRoute.Post("/login", auth.Login)
	authRoute.Get("/profile", lindungi, auth.Profile)
	authRoute.Post("/logout", lindungi, auth.Logout)

	// Kategori: baca boleh semua role (wajib login), tulis hanya admin.
	k := api.Group("/kategori", lindungi)
	k.Get("/", kategori.List)
	k.Get("/:id", kategori.Detail)
	k.Post("/", admin, kategori.Create)
	k.Put("/:id", admin, kategori.Update)
	k.Delete("/:id", admin, kategori.Delete)

	// Barang: baca boleh semua role (wajib login), tulis hanya admin.
	b := api.Group("/barang", lindungi)
	b.Get("/", barang.List)
	b.Get("/:id", barang.Detail)
	b.Post("/", admin, barang.Create)
	b.Put("/:id", admin, barang.Update)
	b.Delete("/:id", admin, barang.Delete)

	// Peminjaman: semua endpoint wajib login; ubah & hapus hanya admin.
	p := api.Group("/peminjaman", lindungi)
	p.Get("/", peminjaman.List)
	p.Get("/:id", peminjaman.Detail)
	p.Post("/", peminjaman.Create)
	p.Put("/:id", admin, peminjaman.Update)
	p.Delete("/:id", admin, peminjaman.Delete)
}
