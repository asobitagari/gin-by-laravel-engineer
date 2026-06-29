package db

import (
	"time"

	"gorm.io/gorm"
)

type AuthorModel struct {
	gorm.Model
	Name  string
	Email *string
}

type BookModel struct {
	gorm.Model
	Title    string
	AuthorID uint
	Price    int
}

type UserModel struct {
	gorm.Model
	Name     string
	Email    string `gorm:"uniqueIndex"`
	Password string
	IsAdmin  bool `gorm:"default:false"`
}

type RefreshTokenModel struct {
	ID        uint      `gorm:"primarykey"`
	UserID    uint      `gorm:"not null"`
	Token     string    `gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time
	CreatedAt time.Time
}
