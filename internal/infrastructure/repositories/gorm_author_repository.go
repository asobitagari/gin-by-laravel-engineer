package repositories

import (
	"errors"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"gorm.io/gorm"
)

var _ domain.AuthorRepository = (*GormAuthorRepository)(nil)

type GormAuthorRepository struct {
	db *gorm.DB
}

func NewGormAuthorRepository(db *gorm.DB) *GormAuthorRepository {
	return &GormAuthorRepository{db: db}
}

func (r *GormAuthorRepository) FindAll() ([]domain.Author, error) {
	var models []db.AuthorModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	authors := make([]domain.Author, len(models))
	for i, m := range models {
		authors[i] = domain.Author{ID: m.ID, Name: m.Name, Email: m.Email}
	}
	return authors, nil
}

func (r *GormAuthorRepository) FindByID(id uint) (domain.Author, error) {
	var m db.AuthorModel
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Author{}, domain.ErrNotFound
		}
		return domain.Author{}, err
	}
	return domain.Author{ID: m.ID, Name: m.Name, Email: m.Email}, nil
}

func (r *GormAuthorRepository) Create(input domain.CreateAuthorInput) (domain.Author, error) {
	m := db.AuthorModel{Name: input.Name, Email: input.Email}
	if err := r.db.Create(&m).Error; err != nil {
		return domain.Author{}, err
	}
	return domain.Author{ID: m.ID, Name: m.Name, Email: m.Email}, nil
}

func (r *GormAuthorRepository) Update(id uint, input domain.UpdateAuthorInput) (domain.Author, error) {
	var m db.AuthorModel
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.Author{}, domain.ErrNotFound
		}
		return domain.Author{}, err
	}
	m.Name = input.Name
	m.Email = input.Email
	if err := r.db.Save(&m).Error; err != nil {
		return domain.Author{}, err
	}
	return domain.Author{ID: m.ID, Name: m.Name, Email: m.Email}, nil
}

func (r *GormAuthorRepository) Delete(id uint) error {
	result := r.db.Delete(&db.AuthorModel{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
