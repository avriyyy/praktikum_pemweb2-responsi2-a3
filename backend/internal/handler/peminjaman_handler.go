package handler

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"invilab/internal/model"
)

var errStokTidakTersedia = errors.New("stok barang tidak tersedia")
var errPeminjamanAktif = errors.New("peminjaman masih aktif")
var errStatusTidakValid = errors.New("perubahan status tidak valid")

// PeminjamanHandler menangani data peminjaman barang.
type PeminjamanHandler struct {
	DB *gorm.DB
}

// NewPeminjamanHandler membuat PeminjamanHandler baru.
func NewPeminjamanHandler(db *gorm.DB) *PeminjamanHandler {
	return &PeminjamanHandler{DB: db}
}

// List menampilkan daftar peminjaman dengan pagination dan filter status.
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
func (h *PeminjamanHandler) Detail(c fiber.Ctx) error {
	id := c.Params("id")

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

	var peminjaman model.Peminjaman
	if err := q.First(&peminjaman, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Gagal(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil detail peminjaman.")
	}

	return Sukses(c, fiber.StatusOK, "Detail peminjaman ditemukan.", peminjaman)
}

// Create menambahkan data peminjaman dan mengurangi stok barang.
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

	var peminjaman model.Peminjaman

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var barang model.Barang

		if err := tx.First(&barang, request.BarangID).Error; err != nil {
			return err
		}

		// Mengurangi stok secara atomik agar stok tidak negatif.
		result := tx.Model(&model.Barang{}).
			Where("id = ? AND jumlah > 0", barang.ID).
			UpdateColumn("jumlah", gorm.Expr("jumlah - 1"))

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errStokTidakTersedia
		}

		peminjaman = model.Peminjaman{
			BarangID:      barang.ID,
			NamaPeminjam:  user.Nama,
			NIM:           user.NIM,
			TanggalPinjam: time.Now(),
			Status:        "Dipinjam",
		}

		if err := tx.Create(&peminjaman).Error; err != nil {
			return err
		}

		return tx.Preload("Barang").First(&peminjaman, peminjaman.ID).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Gagal(c, fiber.StatusNotFound, "Barang tidak ditemukan.")
		}

		if errors.Is(err, errStokTidakTersedia) {
			return Gagal(c, fiber.StatusUnprocessableEntity, "Stok barang tidak tersedia.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal menambahkan peminjaman.")
	}

	return Sukses(c, fiber.StatusCreated, "Peminjaman berhasil ditambahkan.", peminjaman)
}

// Update mengubah status peminjaman dan menambah stok saat barang dikembalikan.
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

	role, _ := c.Locals("role").(string)

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&model.Peminjaman{})

		if role == "anggota" {
			userID, ok := c.Locals("user_id").(uint)
			if !ok || userID == 0 {
				return gorm.ErrRecordNotFound
			}

			var user model.User
			if err := tx.First(&user, userID).Error; err != nil {
				return err
			}

			q = q.Where("nim = ?", user.NIM)
		}

		var peminjaman model.Peminjaman
		if err := q.First(&peminjaman, id).Error; err != nil {
			return err
		}

		// Status hanya boleh berubah dari Dipinjam menjadi Dikembalikan.
		if peminjaman.Status != "Dipinjam" ||
			request.Status != "Dikembalikan" {
			return errStatusTidakValid
		}

		// Stok ditambahkan kembali saat barang dikembalikan.
		if err := tx.Model(&model.Barang{}).
			Where("id = ?", peminjaman.BarangID).
			UpdateColumn("jumlah", gorm.Expr("jumlah + 1")).Error; err != nil {
			return err
		}

		tanggalKembali := time.Now()

		result := tx.Model(&model.Peminjaman{}).
			Where("id = ? AND status = ?", peminjaman.ID, "Dipinjam").
			Updates(map[string]interface{}{
				"status":          "Dikembalikan",
				"tanggal_kembali": tanggalKembali,
			})

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return errStatusTidakValid
		}

		return tx.Preload("Barang").First(&peminjaman, peminjaman.ID).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Gagal(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan.")
		}

		if errors.Is(err, errStatusTidakValid) {
			return Gagal(c, fiber.StatusUnprocessableEntity, "Status peminjaman tidak dapat diubah.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal memperbarui peminjaman.")
	}

	var hasil model.Peminjaman
	if err := h.DB.Preload("Barang").First(&hasil, id).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Status berhasil diperbarui, tetapi gagal mengambil detail.")
	}

	return Sukses(c, fiber.StatusOK, "Peminjaman berhasil diperbarui.", hasil)
}

// Delete menghapus data peminjaman yang sudah dikembalikan.
func (h *PeminjamanHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var peminjaman model.Peminjaman

		if err := tx.First(&peminjaman, id).Error; err != nil {
			return err
		}

		if peminjaman.Status == "Dipinjam" {
			return errPeminjamanAktif
		}

		return tx.Delete(&peminjaman).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Gagal(c, fiber.StatusNotFound, "Data peminjaman tidak ditemukan.")
		}

		if errors.Is(err, errPeminjamanAktif) {
			return Gagal(c, fiber.StatusUnprocessableEntity, "Peminjaman aktif tidak dapat dihapus.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal menghapus data peminjaman.")
	}

	return Sukses(c, fiber.StatusOK, "Data peminjaman berhasil dihapus.", nil)
}
