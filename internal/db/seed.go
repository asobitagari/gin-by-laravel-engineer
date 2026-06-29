package db

import (
	"github.com/asobitagari/gin-by-laravel-engineer/internal/shared"
	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	hashed, err := shared.HashPassword("password")
	if err != nil {
		return err
	}

	admin := UserModel{Name: "Admin", Email: "admin@example.com", Password: hashed, IsAdmin: true}
	if err := db.FirstOrCreate(&admin, UserModel{Email: admin.Email}).Error; err != nil {
		return err
	}

	sosekiEmail := "soseki@example.com"
	author := AuthorModel{Name: "夏目漱石", Email: &sosekiEmail}
	if err := db.FirstOrCreate(&author, AuthorModel{Name: author.Name}).Error; err != nil {
		return err
	}

	book := BookModel{Title: "吾輩は猫である", AuthorID: author.ID, Price: 600}
	if err := db.FirstOrCreate(&book, BookModel{Title: book.Title}).Error; err != nil {
		return err
	}

	return nil
}
