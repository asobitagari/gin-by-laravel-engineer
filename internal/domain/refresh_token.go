package domain

import "time"

type RefreshToken struct {
	UserID    uint
	ExpiresAt time.Time
}

type RefreshTokenRepository interface {
	Create(userID uint, token string, expiresAt time.Time) error
	FindByToken(token string) (*RefreshToken, error)
	DeleteByToken(token string) error
	DeleteByUserID(userID uint) error
}
