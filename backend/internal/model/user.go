package model

import (
	"time"

	"gorm.io/gorm"
)

// User menyimpan data akun pengguna aplikasi.
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Nama      string         `gorm:"size:100;not null" json:"nama"`
	Email     string         `gorm:"size:150;uniqueIndex;not null" json:"email"`
	NIM       string         `gorm:"size:20;uniqueIndex;not null" json:"nim"`
	Password  string         `gorm:"not null" json:"-"`
	Role      string         `gorm:"size:20;not null;default:anggota" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// RegisterRequest digunakan saat pengguna melakukan registrasi.
type RegisterRequest struct {
	Nama     string `json:"nama" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=150"`
	NIM      string `json:"nim" validate:"required,min=5,max=20"`
	Password string `json:"password" validate:"required,min=8"`
}

// LoginRequest digunakan saat pengguna melakukan login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
