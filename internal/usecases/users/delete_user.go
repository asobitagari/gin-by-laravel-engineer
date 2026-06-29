package users

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type DeleteUserUseCase struct {
	repo domain.UserRepository
}

func NewDeleteUserUseCase(repo domain.UserRepository) *DeleteUserUseCase {
	return &DeleteUserUseCase{repo: repo}
}

func (uc *DeleteUserUseCase) Execute(id uint) error {
	return uc.repo.Delete(id)
}
