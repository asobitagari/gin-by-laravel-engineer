package repositories

import (
	"errors"
	"time"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"gorm.io/gorm"
)

var _ domain.RefreshTokenRepository = (*GormRefreshTokenRepository)(nil)

type GormRefreshTokenRepository struct {
	db *gorm.DB
}

func NewGormRefreshTokenRepository(db *gorm.DB) *GormRefreshTokenRepository {
	return &GormRefreshTokenRepository{db: db}
}

func (r *GormRefreshTokenRepository) Create(userID uint, token string, expiresAt time.Time) error {
	m := db.RefreshTokenModel{UserID: userID, Token: token, ExpiresAt: expiresAt}
	return r.db.Create(&m).Error
}

func (r *GormRefreshTokenRepository) FindByToken(token string) (*domain.RefreshToken, error) {
	var m db.RefreshTokenModel
	if err := r.db.Where("token = ?", token).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &domain.RefreshToken{UserID: m.UserID, ExpiresAt: m.ExpiresAt}, nil
}

func (r *GormRefreshTokenRepository) DeleteByToken(token string) error {
	return r.db.Where("token = ?", token).Delete(&db.RefreshTokenModel{}).Error
}

func (r *GormRefreshTokenRepository) DeleteByUserID(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&db.RefreshTokenModel{}).Error
}
