package handler

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"time"

	"invilab/internal/model"
)

// PeminjamanHandler menangani data peminjaman barang.
type PeminjamanHandler struct {
	DB *gorm.DB
}

// NewPeminjamanHandler membuat PeminjamanHandler baru.
func NewPeminjamanHandler(db *gorm.DB) *PeminjamanHandler {
	return &PeminjamanHandler{DB: db}
}

// List menampilkan daftar peminjaman dengan pagination dan filter status.
// Admin dapat melihat semua data, anggota hanya data miliknya.
func (h *PeminjamanHandler) List(c fiber.Ctx) error {
	page, limit, offset := Pagination(c)

	q := h.DB.Model(&model.Peminjaman{}).Preload("Barang")

	role, _ := c.Locals("role").(string)

	if role == "anggota" {
		userID, ok := c.Locals("user_id").(uint)
		if !ok || userID == 0 {
			return Gagal(c, fiber.StatusUnauthorized, "Identitas pengguna tidak valid.")
		}

		var user model.User
		if err := h.DB.First(&user, userID).Error; err != nil {
			return Gagal(c, fiber.StatusUnauthorized, "Pengguna tidak ditemukan.")
		}

		q = q.Where("nim = ?", user.NIM)
	}

	status := c.Query("status")
	if status != "" {
		if status != "Dipinjam" && status != "Dikembalikan" {
			return Gagal(c, fiber.StatusUnprocessableEntity, "Status peminjaman tidak valid.")
		}
		q = q.Where("status = ?", status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal menghitung data peminjaman.")
	}

	var daftar []model.Peminjaman
	if err := q.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&daftar).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil data peminjaman.")
	}

	return Sukses(c, fiber.StatusOK, "Daftar peminjaman ditemukan.", fiber.Map{
		"items":      daftar,
		"pagination": MetaPagination(page, limit, total),
	})
}

// Detail menampilkan detail peminjaman berdasarkan ID.
// Anggota hanya dapat melihat peminjaman miliknya sendiri.
func (h *PeminjamanHandler) Detail(c fiber.Ctx) error {
	id := c.Params("id")

	var peminjaman model.Peminjaman
	q := h.DB.Preload("Barang")

	role, _ := c.Locals("role").(string)

	if role == "anggota" {
		userID, ok := c.Locals("user_id").(uint)
		if !ok || userID == 0 {
			return Gagal(c, fiber.StatusUnauthorized, "Identitas pengguna tidak valid.")
		}

		var user model.User
		if err := h.DB.First(&user, userID).Error; err != nil {
			return Gagal(c, fiber.StatusUnauthorized, "Pengguna tidak ditemukan.")
		}

		q = q.Where("nim = ?", user.NIM)
	}

	if err := q.First(&peminjaman, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return Gagal(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil detail peminjaman.")
	}

	return Sukses(c, fiber.StatusOK, "Detail peminjaman ditemukan.", peminjaman)
}

// Create menambahkan data peminjaman baru.
func (h *PeminjamanHandler) Create(c fiber.Ctx) error {
	var request struct {
		BarangID uint `json:"barang_id" validate:"required"`
	}

	if err := c.Bind().Body(&request); err != nil {
		return Gagal(c, fiber.StatusBadRequest, "Format request tidak valid.")
	}

	if !Validasi(c, request) {
		return nil
	}

	userID, ok := c.Locals("user_id").(uint)
	if !ok || userID == 0 {
		return Gagal(c, fiber.StatusUnauthorized, "Identitas pengguna tidak valid.")
	}

	var user model.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		return Gagal(c, fiber.StatusUnauthorized, "Pengguna tidak ditemukan.")
	}

	var barang model.Barang
	if err := h.DB.First(&barang, request.BarangID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return Gagal(c, fiber.StatusNotFound, "Barang tidak ditemukan.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil data barang.")
	}

	peminjaman := model.Peminjaman{
		BarangID:      barang.ID,
		NamaPeminjam:  user.Nama,
		NIM:           user.NIM,
		TanggalPinjam: time.Now(),
		Status:        "Dipinjam",
	}

	if err := h.DB.Create(&peminjaman).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal menambahkan peminjaman.")
	}

	if err := h.DB.Preload("Barang").First(&peminjaman, peminjaman.ID).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Peminjaman berhasil dibuat, tetapi gagal mengambil detail.")
	}

	return Sukses(c, fiber.StatusCreated, "Peminjaman berhasil ditambahkan.", peminjaman)
}

// Update mengubah status peminjaman.
// Anggota hanya dapat mengubah peminjaman miliknya sendiri.
func (h *PeminjamanHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")

	var request struct {
		Status string `json:"status" validate:"required,oneof=Dipinjam Dikembalikan"`
	}

	if err := c.Bind().Body(&request); err != nil {
		return Gagal(c, fiber.StatusBadRequest, "Format request tidak valid.")
	}

	if !Validasi(c, request) {
		return nil
	}

	q := h.DB.Model(&model.Peminjaman{})
	role, _ := c.Locals("role").(string)

	if role == "anggota" {
		userID, ok := c.Locals("user_id").(uint)
		if !ok || userID == 0 {
			return Gagal(c, fiber.StatusUnauthorized, "Identitas pengguna tidak valid.")
		}

		var user model.User
		if err := h.DB.First(&user, userID).Error; err != nil {
			return Gagal(c, fiber.StatusUnauthorized, "Pengguna tidak ditemukan.")
		}

		q = q.Where("nim = ?", user.NIM)
	}

	var peminjaman model.Peminjaman
	if err := q.First(&peminjaman, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return Gagal(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil data peminjaman.")
	}

	updates := map[string]interface{}{
		"status": request.Status,
	}

	if request.Status == "Dikembalikan" {
		tanggalKembali := time.Now()
		updates["tanggal_kembali"] = tanggalKembali
	} else {
		updates["tanggal_kembali"] = nil
	}

	if err := h.DB.Model(&peminjaman).Updates(updates).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal memperbarui peminjaman.")
	}

	if err := h.DB.Preload("Barang").First(&peminjaman, peminjaman.ID).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Status berhasil diperbarui, tetapi gagal mengambil detail.")
	}

	return Sukses(c, fiber.StatusOK, "Peminjaman berhasil diperbarui.", peminjaman)
}

// Delete menghapus data peminjaman berdasarkan ID.
func (h *PeminjamanHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")

	var peminjaman model.Peminjaman
	if err := h.DB.First(&peminjaman, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return Gagal(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil data peminjaman.")
	}

	if err := h.DB.Delete(&peminjaman).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal menghapus data peminjaman.")
	}

	return Sukses(c, fiber.StatusOK, "Data peminjaman berhasil dihapus.", nil)
}
