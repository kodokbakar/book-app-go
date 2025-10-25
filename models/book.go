package models

import (
	"time"
	"github.com/jinzhu/gorm"
)

type Book struct {
	ID        uint      `gorm:"primary_key"`
	Title     string	`gorm:"not null"`
	Author    string	`gorm:"not null"`
	PublishedYear *int	`gorm:"column:published_year"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Book{}).Error
}