package model

import "time"

const (
	StatusDipinjam     = "dipinjam"
	StatusDikembalikan = "dikembalikan"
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
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (Peminjaman) TableName() string { return "peminjaman" }
