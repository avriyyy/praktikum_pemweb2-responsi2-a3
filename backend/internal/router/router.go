package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"invilab/internal/handler"
)

// Setup mendaftarkan semua route API.
// Urutan middleware penting: pengecekan role ditulis SEBELUM handler,
// karena Fiber v3 menjalankan handler sesuai urutan penulisan.
func Setup(app *fiber.App, db *gorm.DB, jwtSecret string) {
	kategori := handler.NewKategoriHandler(db)
	barang := handler.NewBarangHandler(db)

	api := app.Group("/api")

	// Cek status, dipakai untuk memastikan API hidup saat deployment.
	api.Get("/status", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"message": "InviLab API berjalan.",
		})
	})

	// Kategori: baca boleh semua role, tulis hanya admin.
	// (Middleware lindungi & admin dipasang saat branch jobdesk-2 digabung ke main.)
	k := api.Group("/kategori")
	k.Get("/", kategori.List)
	k.Get("/:id", kategori.Detail)
	k.Post("/", kategori.Create)
	k.Put("/:id", kategori.Update)
	k.Delete("/:id", kategori.Delete)

	// Barang: baca boleh semua role, tulis hanya admin.
	b := api.Group("/barang")
	b.Get("/", barang.List)
	b.Get("/:id", barang.Detail)
	b.Post("/", barang.Create)
	b.Put("/:id", barang.Update)
	b.Delete("/:id", barang.Delete)

}
