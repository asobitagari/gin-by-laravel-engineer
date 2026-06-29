package domain

type Author struct {
	ID    uint
	Name  string
	Email *string
}

type CreateAuthorInput struct {
	Name  string
	Email *string
}

type UpdateAuthorInput struct {
	Name  string
	Email *string
}

type AuthorRepository interface {
	FindAll() ([]Author, error)
	FindByID(id uint) (Author, error)
	Create(input CreateAuthorInput) (Author, error)
	Update(id uint, input UpdateAuthorInput) (Author, error)
	Delete(id uint) error
}
