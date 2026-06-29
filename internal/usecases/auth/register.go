package auth

import (
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/shared"
)

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

type RegisterUseCase struct {
	userRepo domain.UserRepository
}

func NewRegisterUseCase(userRepo domain.UserRepository) *RegisterUseCase {
	return &RegisterUseCase{userRepo: userRepo}
}

func (uc *RegisterUseCase) Execute(input RegisterInput) (domain.User, error) {
	hashed, err := shared.HashPassword(input.Password)
	if err != nil {
		return domain.User{}, err
	}
	user, err := uc.userRepo.Create(domain.CreateUserInput{
		Name:     input.Name,
		Email:    input.Email,
		Password: hashed,
	})
	if err != nil {
		return domain.User{}, domain.ErrEmailAlreadyExists
	}
	return user, nil
}
