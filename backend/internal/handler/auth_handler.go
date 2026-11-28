package handler

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"invilab/internal/model"
)

// AuthHandler menangani registrasi dan login.
type AuthHandler struct {
	DB        *gorm.DB
	JWTSecret string
}

// NewAuthHandler membuat AuthHandler baru.
func NewAuthHandler(db *gorm.DB, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		DB:        db,
		JWTSecret: jwtSecret,
	}
}

// Claims adalah data yang disimpan di dalam JWT.
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Register mendaftarkan pengguna baru.
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req model.RegisterRequest

	if err := c.Bind().JSON(&req); err != nil {
		return Gagal(c, fiber.StatusBadRequest, "Format data tidak valid.")
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.NIM = strings.TrimSpace(req.NIM)

	if !Validasi(c, &req) {
		return nil
	}

	// Pastikan email atau NIM belum digunakan.
	var jumlah int64
	if err := h.DB.Model(&model.User{}).
		Where("email = ? OR nim = ?", req.Email, req.NIM).
		Count(&jumlah).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal memeriksa data pengguna.")
	}

	if jumlah > 0 {
		return Gagal(c, fiber.StatusUnprocessableEntity, "Email atau NIM sudah terdaftar.")
	}

	// Password diubah menjadi hash bcrypt sebelum disimpan.
	hashPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal memproses password.")
	}

	user := model.User{
		Nama:     req.Nama,
		Email:    req.Email,
		NIM:      req.NIM,
		Password: string(hashPassword),
		Role:     "anggota",
	}

	if err := h.DB.Create(&user).Error; err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal mendaftarkan pengguna.")
	}

	return Sukses(c, fiber.StatusCreated, "Registrasi berhasil.", fiber.Map{
		"id":    user.ID,
		"nama":  user.Nama,
		"email": user.Email,
		"nim":   user.NIM,
		"role":  user.Role,
	})
}

// Login memverifikasi email dan password lalu menghasilkan JWT.
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req model.LoginRequest

	if err := c.Bind().JSON(&req); err != nil {
		return Gagal(c, fiber.StatusBadRequest, "Format data tidak valid.")
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if !Validasi(c, &req) {
		return nil
	}

	var user model.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Gagal(c, fiber.StatusUnauthorized, "Email atau password salah.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal memproses login.")
	}

	// Bandingkan password input dengan hash yang tersimpan.
	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	); err != nil {
		return Gagal(c, fiber.StatusUnauthorized, "Email atau password salah.")
	}

	// JWT berlaku selama 24 jam.
	waktuSekarang := time.Now()
	waktuKedaluwarsa := waktuSekarang.Add(24 * time.Hour)

	claims := Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.Email,
			IssuedAt:  jwt.NewNumericDate(waktuSekarang),
			ExpiresAt: jwt.NewNumericDate(waktuKedaluwarsa),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(h.JWTSecret))
	if err != nil {
		return Gagal(c, fiber.StatusInternalServerError, "Gagal membuat token.")
	}

	return Sukses(c, fiber.StatusOK, "Login berhasil.", fiber.Map{
		"token": tokenString,
		"user": fiber.Map{
			"id":    user.ID,
			"nama":  user.Nama,
			"email": user.Email,
			"nim":   user.NIM,
			"role":  user.Role,
		},
	})
}

// Profile menampilkan profil pengguna yang sedang login.
func (h *AuthHandler) Profile(c fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(uint)
	if !ok || userID == 0 {
		return Gagal(c, fiber.StatusUnauthorized, "Identitas pengguna tidak valid.")
	}

	var user model.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Gagal(c, fiber.StatusUnauthorized, "Pengguna tidak ditemukan.")
		}

		return Gagal(c, fiber.StatusInternalServerError, "Gagal mengambil profil pengguna.")
	}

	return Sukses(c, fiber.StatusOK, "Profil berhasil diambil.", fiber.Map{
		"id":    user.ID,
		"nama":  user.Nama,
		"email": user.Email,
		"nim":   user.NIM,
		"role":  user.Role,
	})
}

// Logout mengakhiri sesi dari sisi client dengan menghapus token JWT.
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	return Sukses(c, fiber.StatusOK, "Logout berhasil. Silakan hapus token dari client.", nil)
}
