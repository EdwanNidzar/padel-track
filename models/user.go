package models

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"unique;not null" json:"email"`
	// Tambahkan type:varchar(255) untuk memastikan hash tidak terpotong
	Password  string    `gorm:"type:varchar(255);not null" json:"-"` 
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}