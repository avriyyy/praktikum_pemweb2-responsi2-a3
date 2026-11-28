package seed

import (
	"gorm.io/gorm"

	"invilab/internal/model"
)

// Run mengisi data contoh barang kalau tabel barang masih kosong.
func Run(db *gorm.DB) {
	// Data contoh barang hanya diisi sekali, kalau tabel barang masih kosong.
	var jumlahBarang int64
	db.Model(&model.Barang{}).Count(&jumlahBarang)
	if jumlahBarang > 0 {
		return
	}

	barang := []model.Barang{
		{KodeBarang: "BRG-001", Nama: "Laptop Lenovo ThinkPad", KategoriID: 1, Jumlah: 5, Kondisi: "Baik", Lokasi: "Lab A"},
		{KodeBarang: "BRG-002", Nama: "Kabel HDMI 2m", KategoriID: 4, Jumlah: 12, Kondisi: "Baik", Lokasi: "Lab A"},
		{KodeBarang: "BRG-003", Nama: "Arduino Uno R3", KategoriID: 3, Jumlah: 8, Kondisi: "Baik", Lokasi: "Lab B"},
		{KodeBarang: "BRG-004", Nama: "Multimeter Digital", KategoriID: 3, Jumlah: 6, Kondisi: "Baik", Lokasi: "Lab B"},
		{KodeBarang: "BRG-005", Nama: "Router TP-Link", KategoriID: 4, Jumlah: 3, Kondisi: "Baik", Lokasi: "Lab A"},
		{KodeBarang: "BRG-006", Nama: "Obeng Set 6 Pcs", KategoriID: 2, Jumlah: 10, Kondisi: "Baik", Lokasi: "Lab B"},
		{KodeBarang: "BRG-007", Nama: "Proyektor Epson", KategoriID: 3, Jumlah: 2, Kondisi: "Perawatan", Lokasi: "Lab A"},
		{KodeBarang: "BRG-008", Nama: "Kabel LAN Cat6 5m", KategoriID: 4, Jumlah: 15, Kondisi: "Baik", Lokasi: "Lab A"},
	}
	for i := range barang {
		db.Create(&barang[i])
	}

}
