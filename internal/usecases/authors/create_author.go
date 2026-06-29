package authors

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type CreateAuthorUseCase struct {
	repo domain.AuthorRepository
}

func NewCreateAuthorUseCase(repo domain.AuthorRepository) *CreateAuthorUseCase {
	return &CreateAuthorUseCase{repo: repo}
}

func (uc *CreateAuthorUseCase) Execute(input domain.CreateAuthorInput) (domain.Author, error) {
	return uc.repo.Create(input)
}
