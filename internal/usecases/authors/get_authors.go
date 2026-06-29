package authors

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type GetAuthorsUseCase struct {
	repo domain.AuthorRepository
}

func NewGetAuthorsUseCase(repo domain.AuthorRepository) *GetAuthorsUseCase {
	return &GetAuthorsUseCase{repo: repo}
}

func (uc *GetAuthorsUseCase) Execute() ([]domain.Author, error) {
	return uc.repo.FindAll()
}
