package auth

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type LogoutUseCase struct {
	refreshTokenRepo domain.RefreshTokenRepository
}

func NewLogoutUseCase(refreshTokenRepo domain.RefreshTokenRepository) *LogoutUseCase {
	return &LogoutUseCase{refreshTokenRepo: refreshTokenRepo}
}

func (uc *LogoutUseCase) Execute(token string) error {
	return uc.refreshTokenRepo.DeleteByToken(token)
}
