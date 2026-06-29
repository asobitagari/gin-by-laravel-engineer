package books

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type GetBooksUseCase struct {
	repo domain.BookRepository
}

func NewGetBooksUseCase(repo domain.BookRepository) *GetBooksUseCase {
	return &GetBooksUseCase{repo: repo}
}

func (uc *GetBooksUseCase) Execute() ([]domain.Book, error) {
	return uc.repo.FindAll()
}
