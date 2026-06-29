package domain

type User struct {
	ID      uint
	Name    string
	Email   string
	IsAdmin bool
}

type UserWithPassword struct {
	User
	Password string
}

type CreateUserInput struct {
	Name     string
	Email    string
	Password string
	IsAdmin  bool
}

type UpdateUserInput struct {
	Name    string
	Email   string
	IsAdmin bool
}

type UserRepository interface {
	FindAll() ([]User, error)
	FindByID(id uint) (User, error)
	FindByEmail(email string) (UserWithPassword, error)
	Create(input CreateUserInput) (User, error)
	Update(id uint, input UpdateUserInput) (User, error)
	UpdatePassword(id uint, hashedPassword string) error
	Delete(id uint) error
}
