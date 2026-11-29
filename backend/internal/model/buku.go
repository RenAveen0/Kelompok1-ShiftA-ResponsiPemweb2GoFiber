package model

import "time"

type Buku struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Judul      string    `gorm:"size:200;not null" json:"judul"`
	Penulis    string    `gorm:"size:150;not null" json:"penulis"`
	Tahun      int       `json:"tahun"`
	Stok       int       `gorm:"not null;default:0" json:"stok"`
	KategoriID uint      `gorm:"not null;index" json:"kategori_id"`
	Kategori   *Kategori `gorm:"foreignKey:KategoriID" json:"kategori,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
