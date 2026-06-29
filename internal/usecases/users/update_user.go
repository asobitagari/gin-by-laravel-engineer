package users

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type UpdateUserUseCase struct {
	repo domain.UserRepository
}

func NewUpdateUserUseCase(repo domain.UserRepository) *UpdateUserUseCase {
	return &UpdateUserUseCase{repo: repo}
}

func (uc *UpdateUserUseCase) Execute(id uint, input domain.UpdateUserInput) (domain.User, error) {
	return uc.repo.Update(id, input)
}
