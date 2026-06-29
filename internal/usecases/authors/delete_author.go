package authors

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type DeleteAuthorUseCase struct {
	repo domain.AuthorRepository
}

func NewDeleteAuthorUseCase(repo domain.AuthorRepository) *DeleteAuthorUseCase {
	return &DeleteAuthorUseCase{repo: repo}
}

func (uc *DeleteAuthorUseCase) Execute(id uint) error {
	return uc.repo.Delete(id)
}
