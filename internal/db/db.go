package db

import (
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Open() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "sqlite.db"
	}
	return gorm.Open(sqlite.Open(dsn), &gorm.Config{})
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&AuthorModel{}, &BookModel{}, &UserModel{}, &RefreshTokenModel{})
}
