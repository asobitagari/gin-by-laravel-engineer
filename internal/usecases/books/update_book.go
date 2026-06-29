package books

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type UpdateBookUseCase struct {
	repo domain.BookRepository
}

func NewUpdateBookUseCase(repo domain.BookRepository) *UpdateBookUseCase {
	return &UpdateBookUseCase{repo: repo}
}

func (uc *UpdateBookUseCase) Execute(id uint, input domain.UpdateBookInput) (domain.Book, error) {
	return uc.repo.Update(id, input)
}
