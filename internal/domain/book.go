package domain

type Book struct {
	ID       uint
	Title    string
	AuthorID uint
	Price    int
}

type CreateBookInput struct {
	Title    string
	AuthorID uint
	Price    int
}

type UpdateBookInput struct {
	Title    string
	AuthorID uint
	Price    int
}

type BookRepository interface {
	FindAll() ([]Book, error)
	FindByID(id uint) (Book, error)
	Create(input CreateBookInput) (Book, error)
	Update(id uint, input UpdateBookInput) (Book, error)
	Delete(id uint) error
}
