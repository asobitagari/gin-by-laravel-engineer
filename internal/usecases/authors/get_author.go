package authors

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type GetAuthorUseCase struct {
	repo domain.AuthorRepository
}

func NewGetAuthorUseCase(repo domain.AuthorRepository) *GetAuthorUseCase {
	return &GetAuthorUseCase{repo: repo}
}

func (uc *GetAuthorUseCase) Execute(id uint) (domain.Author, error) {
	return uc.repo.FindByID(id)
}
