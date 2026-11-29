package model

import "time"

const (
	PeranAdmin  = "admin"
	PeranMember = "member"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	Email     string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"size:255;not null" json:"-"` // tidak pernah muncul di respons
	Peran     string    `gorm:"size:20;not null;default:member" json:"peran"`
	CreatedAt time.Time `json:"created_at"`
}
