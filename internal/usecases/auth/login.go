package auth

import (
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/shared"
)

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	AccessToken  string
	RefreshToken string
}

type LoginUseCase struct {
	userRepo         domain.UserRepository
	refreshTokenRepo domain.RefreshTokenRepository
}

func NewLoginUseCase(userRepo domain.UserRepository, refreshTokenRepo domain.RefreshTokenRepository) *LoginUseCase {
	return &LoginUseCase{userRepo: userRepo, refreshTokenRepo: refreshTokenRepo}
}

func (uc *LoginUseCase) Execute(input LoginInput) (LoginOutput, error) {
	user, err := uc.userRepo.FindByEmail(input.Email)
	if err != nil {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}
	if err := shared.VerifyPassword(input.Password, user.Password); err != nil {
		return LoginOutput{}, domain.ErrInvalidCredentials
	}
	accessToken, err := shared.GenerateAccessToken(user.ID)
	if err != nil {
		return LoginOutput{}, err
	}
	refreshToken, err := shared.GenerateRefreshToken()
	if err != nil {
		return LoginOutput{}, err
	}
	expiresAt := shared.RefreshTokenExpiresAt()
	if err := uc.refreshTokenRepo.Create(user.ID, refreshToken, expiresAt); err != nil {
		return LoginOutput{}, err
	}
	return LoginOutput{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}
