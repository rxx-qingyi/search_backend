package models

import (
	"time"

	"gorm.io/gorm"
)

type Bookmark struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null;size:255"`        // 网站名称
	URL         string         `json:"url" gorm:"not null;size:500"`         // 网址
	Description string         `json:"description" gorm:"type:text"`        // 描述
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

