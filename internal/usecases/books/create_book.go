package books

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type CreateBookUseCase struct {
	repo domain.BookRepository
}

func NewCreateBookUseCase(repo domain.BookRepository) *CreateBookUseCase {
	return &CreateBookUseCase{repo: repo}
}

func (uc *CreateBookUseCase) Execute(input domain.CreateBookInput) (domain.Book, error) {
	return uc.repo.Create(input)
}
