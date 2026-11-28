package seed

import (
	"gorm.io/gorm"

	"invilab/internal/model"
)

// Run mengisi data contoh kategori dan barang kalau tabel kategori masih kosong.
func Run(db *gorm.DB) {
	// Data contoh (kategori, barang, peminjaman) hanya diisi sekali,
	// kalau tabel kategori masih kosong.
	var jumlahKategori int64
	db.Model(&model.Kategori{}).Count(&jumlahKategori)
	if jumlahKategori > 0 {
		return
	}

	kategoris := []model.Kategori{
		{Nama: "Laptop", Deskripsi: "Laptop dan aksesorinya"},
		{Nama: "Perkakas", Deskripsi: "Obeng, tang, dan perkakas lain"},
		{Nama: "Elektronik", Deskripsi: "Alat ukur dan komponen elektronik"},
		{Nama: "Jaringan", Deskripsi: "Router, kabel, dan perangkat jaringan"},
	}
	for i := range kategoris {
		db.Create(&kategoris[i])
	}

	barang := []model.Barang{
		{KodeBarang: "BRG-001", Nama: "Laptop Lenovo ThinkPad", KategoriID: kategoris[0].ID, Jumlah: 5, Kondisi: "Baik", Lokasi: "Lab A"},
		{KodeBarang: "BRG-002", Nama: "Kabel HDMI 2m", KategoriID: kategoris[3].ID, Jumlah: 12, Kondisi: "Baik", Lokasi: "Lab A"},
		{KodeBarang: "BRG-003", Nama: "Arduino Uno R3", KategoriID: kategoris[2].ID, Jumlah: 8, Kondisi: "Baik", Lokasi: "Lab B"},
		{KodeBarang: "BRG-004", Nama: "Multimeter Digital", KategoriID: kategoris[2].ID, Jumlah: 6, Kondisi: "Baik", Lokasi: "Lab B"},
		{KodeBarang: "BRG-005", Nama: "Router TP-Link", KategoriID: kategoris[3].ID, Jumlah: 3, Kondisi: "Baik", Lokasi: "Lab A"},
		{KodeBarang: "BRG-006", Nama: "Obeng Set 6 Pcs", KategoriID: kategoris[1].ID, Jumlah: 10, Kondisi: "Baik", Lokasi: "Lab B"},
		{KodeBarang: "BRG-007", Nama: "Proyektor Epson", KategoriID: kategoris[2].ID, Jumlah: 2, Kondisi: "Perawatan", Lokasi: "Lab A"},
		{KodeBarang: "BRG-008", Nama: "Kabel LAN Cat6 5m", KategoriID: kategoris[3].ID, Jumlah: 15, Kondisi: "Baik", Lokasi: "Lab A"},
	}
	for i := range barang {
		db.Create(&barang[i])
	}
}
