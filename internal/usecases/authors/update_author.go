package authors

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type UpdateAuthorUseCase struct {
	repo domain.AuthorRepository
}

func NewUpdateAuthorUseCase(repo domain.AuthorRepository) *UpdateAuthorUseCase {
	return &UpdateAuthorUseCase{repo: repo}
}

func (uc *UpdateAuthorUseCase) Execute(id uint, input domain.UpdateAuthorInput) (domain.Author, error) {
	return uc.repo.Update(id, input)
}
