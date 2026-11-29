package model

import "time"

type Kategori struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;uniqueIndex;not null" json:"nama"`
	Deskripsi string    `gorm:"size:255" json:"deskripsi"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
