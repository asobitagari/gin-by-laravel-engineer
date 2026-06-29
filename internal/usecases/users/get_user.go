package users

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type GetUserUseCase struct {
	repo domain.UserRepository
}

func NewGetUserUseCase(repo domain.UserRepository) *GetUserUseCase {
	return &GetUserUseCase{repo: repo}
}

func (uc *GetUserUseCase) Execute(id uint) (domain.User, error) {
	return uc.repo.FindByID(id)
}
