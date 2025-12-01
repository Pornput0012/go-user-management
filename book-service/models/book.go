package models

import (
	"time"
)

type Book struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	BookName  string    `gorm:"type:varchar(255);not null" json:"book_name"`
	Price     int32     `gorm:"not null" json:"price"`
	AuthorID  uint64      `gorm:"not null;index" json:"author_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName กำหนดชื่อ table ใน database
func (Book) TableName() string {
	return "books"
}
