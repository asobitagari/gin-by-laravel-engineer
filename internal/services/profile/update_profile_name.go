package profile

import "github.com/asobitagari/gin-by-laravel-engineer/internal/domain"

type UpdateProfileNameService struct {
	repo domain.UserRepository
}

func NewUpdateProfileNameService(repo domain.UserRepository) *UpdateProfileNameService {
	return &UpdateProfileNameService{repo: repo}
}

func (s *UpdateProfileNameService) Execute(userID uint, name string) (domain.User, error) {
	current, err := s.repo.FindByID(userID)
	if err != nil {
		return domain.User{}, err
	}
	return s.repo.Update(userID, domain.UpdateUserInput{
		Name:    name,
		Email:   current.Email,
		IsAdmin: current.IsAdmin,
	})
}
