package repositories

import (
	"errors"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"gorm.io/gorm"
)

var _ domain.BookRepository = (*GormBookRepository)(nil)

type GormBookRepository struct {
	db *gorm.DB
}

func NewGormBookRepository(db *gorm.DB) *GormBookRepository {
	return &GormBookRepository{db: db}
}

func (r *GormBookRepository) FindAll() ([]domain.Book, error) {
	var models []db.BookModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	books := make([]domain.Book, len(models))
	for i, m := range models {
		books[i] = domain.Book{ID: m.ID, Title: m.Title, AuthorID: m.AuthorID, Price: m.Price}
	}
	return books, nil
}

func (r *GormBookRepository) FindByID(id uint) (domain.Book, error) {
	var m db.BookModel
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Book{}, domain.ErrNotFound
		}
		return domain.Book{}, err
	}
	return domain.Book{ID: m.ID, Title: m.Title, AuthorID: m.AuthorID, Price: m.Price}, nil
}

func (r *GormBookRepository) Create(input domain.CreateBookInput) (domain.Book, error) {
	m := db.BookModel{Title: input.Title, AuthorID: input.AuthorID, Price: input.Price}
	if err := r.db.Create(&m).Error; err != nil {
		return domain.Book{}, err
	}
	return domain.Book{ID: m.ID, Title: m.Title, AuthorID: m.AuthorID, Price: m.Price}, nil
}

func (r *GormBookRepository) Update(id uint, input domain.UpdateBookInput) (domain.Book, error) {
	var m db.BookModel
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Book{}, domain.ErrNotFound
		}
		return domain.Book{}, err
	}
	m.Title = input.Title
	m.AuthorID = input.AuthorID
	m.Price = input.Price
	if err := r.db.Save(&m).Error; err != nil {
		return domain.Book{}, err
	}
	return domain.Book{ID: m.ID, Title: m.Title, AuthorID: m.AuthorID, Price: m.Price}, nil
}

func (r *GormBookRepository) Delete(id uint) error {
	result := r.db.Delete(&db.BookModel{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
