package auth

import (
	"time"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/shared"
)

type RefreshTokenOutput struct {
	AccessToken string
}

type RefreshTokenUseCase struct {
	refreshTokenRepo domain.RefreshTokenRepository
}

func NewRefreshTokenUseCase(refreshTokenRepo domain.RefreshTokenRepository) *RefreshTokenUseCase {
	return &RefreshTokenUseCase{refreshTokenRepo: refreshTokenRepo}
}

func (uc *RefreshTokenUseCase) Execute(refreshToken string) (RefreshTokenOutput, error) {
	token, err := uc.refreshTokenRepo.FindByToken(refreshToken)
	if err != nil {
		return RefreshTokenOutput{}, err
	}
	if time.Now().After(token.ExpiresAt) {
		return RefreshTokenOutput{}, domain.ErrTokenExpired
	}
	accessToken, err := shared.GenerateAccessToken(token.UserID)
	if err != nil {
		return RefreshTokenOutput{}, err
	}
	return RefreshTokenOutput{AccessToken: accessToken}, nil
}
