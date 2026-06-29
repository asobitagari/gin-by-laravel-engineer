package books

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type GetBookUseCase struct {
	repo domain.BookRepository
}

func NewGetBookUseCase(repo domain.BookRepository) *GetBookUseCase {
	return &GetBookUseCase{repo: repo}
}

func (uc *GetBookUseCase) Execute(id uint) (domain.Book, error) {
	return uc.repo.FindByID(id)
}
