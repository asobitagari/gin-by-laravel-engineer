package repositories

import (
	"errors"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"gorm.io/gorm"
)

var _ domain.UserRepository = (*GormUserRepository)(nil)

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}

func toUser(m db.UserModel) domain.User {
	return domain.User{ID: m.ID, Name: m.Name, Email: m.Email, IsAdmin: m.IsAdmin}
}

func (r *GormUserRepository) FindAll() ([]domain.User, error) {
	var models []db.UserModel
	if err := r.db.Find(&models).Error; err != nil {
		return nil, err
	}
	users := make([]domain.User, len(models))
	for i, m := range models {
		users[i] = toUser(m)
	}
	return users, nil
}

func (r *GormUserRepository) FindByID(id uint) (domain.User, error) {
	var m db.UserModel
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	return toUser(m), nil
}

func (r *GormUserRepository) FindByEmail(email string) (domain.UserWithPassword, error) {
	var m db.UserModel
	if err := r.db.Where("email = ?", email).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.UserWithPassword{}, domain.ErrNotFound
		}
		return domain.UserWithPassword{}, err
	}
	return domain.UserWithPassword{User: toUser(m), Password: m.Password}, nil
}

func (r *GormUserRepository) Create(input domain.CreateUserInput) (domain.User, error) {
	m := db.UserModel{Name: input.Name, Email: input.Email, Password: input.Password, IsAdmin: input.IsAdmin}
	if err := r.db.Create(&m).Error; err != nil {
		return domain.User{}, err
	}
	return toUser(m), nil
}

func (r *GormUserRepository) Update(id uint, input domain.UpdateUserInput) (domain.User, error) {
	var m db.UserModel
	if err := r.db.First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	m.Name = input.Name
	m.Email = input.Email
	m.IsAdmin = input.IsAdmin
	if err := r.db.Save(&m).Error; err != nil {
		return domain.User{}, err
	}
	return toUser(m), nil
}

func (r *GormUserRepository) UpdatePassword(id uint, hashedPassword string) error {
	return r.db.Model(&db.UserModel{}).Where("id = ?", id).Update("password", hashedPassword).Error
}

func (r *GormUserRepository) Delete(id uint) error {
	result := r.db.Delete(&db.UserModel{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
