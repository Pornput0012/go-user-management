package models

import "time"

type Author struct {
	ID        uint      `json:"id"`
	AuthorName  string    `gorm:"type:varchar(255);not null" json:"author_name"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
