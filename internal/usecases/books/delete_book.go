package books

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type DeleteBookUseCase struct {
	repo domain.BookRepository
}

func NewDeleteBookUseCase(repo domain.BookRepository) *DeleteBookUseCase {
	return &DeleteBookUseCase{repo: repo}
}

func (uc *DeleteBookUseCase) Execute(id uint) error {
	return uc.repo.Delete(id)
}
