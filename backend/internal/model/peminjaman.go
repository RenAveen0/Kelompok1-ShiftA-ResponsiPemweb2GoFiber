package model

import (
	"math"
	"time"
)

const (
	StatusDipinjam     = "dipinjam"
	StatusDikembalikan = "dikembalikan"

	// Aturan perpustakaan
	DendaPerHari     = 1000 // rupiah per hari keterlambatan
	MaksPinjamAktif  = 3    // maksimal buku yang boleh dipinjam bersamaan per pengguna
	MaksPerpanjangan = 2    // maksimal perpanjangan per peminjaman
	HariPerpanjangan = 7    // tambahan hari tiap perpanjangan
)

type Peminjaman struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"not null;index" json:"user_id"`
	User           *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BukuID         uint       `gorm:"not null;index" json:"buku_id"`
	Buku           *Buku      `gorm:"foreignKey:BukuID" json:"buku,omitempty"`
	TanggalPinjam  time.Time  `json:"tanggal_pinjam"`
	JatuhTempo     time.Time  `json:"jatuh_tempo"`
	TanggalKembali *time.Time `json:"tanggal_kembali"`
	Status         string     `gorm:"size:20;not null;default:dipinjam;index" json:"status"`
	Catatan        string     `gorm:"size:255" json:"catatan"`
	Perpanjangan   int        `gorm:"not null;default:0" json:"perpanjangan"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	// Dihitung saat respons, tidak disimpan di database.
	Terlambat     bool `gorm:"-" json:"terlambat"`
	HariTerlambat int  `gorm:"-" json:"hari_terlambat"`
	Denda         int  `gorm:"-" json:"denda"`
}

func (Peminjaman) TableName() string { return "peminjaman" }

// Hitung mengisi status keterlambatan dan denda. Jika sudah dikembalikan,
// patokannya tanggal kembali; jika belum, patokannya waktu sekarang.
func (p *Peminjaman) Hitung(now time.Time) {
	p.Terlambat, p.HariTerlambat, p.Denda = false, 0, 0
	akhir := now
	if p.TanggalKembali != nil {
		akhir = *p.TanggalKembali
	}
	if akhir.After(p.JatuhTempo) {
		p.HariTerlambat = int(math.Ceil(akhir.Sub(p.JatuhTempo).Hours() / 24))
		p.Denda = p.HariTerlambat * DendaPerHari
		p.Terlambat = true
	}
}
