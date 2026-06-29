package profile

import (
	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/shared"
)

type UpdatePasswordService struct {
	repo domain.UserRepository
}

func NewUpdatePasswordService(repo domain.UserRepository) *UpdatePasswordService {
	return &UpdatePasswordService{repo: repo}
}

func (s *UpdatePasswordService) Execute(userID uint, currentPassword, newPassword string) error {
	current, err := s.repo.FindByID(userID)
	if err != nil {
		return err
	}
	userWithPw, err := s.repo.FindByEmail(current.Email)
	if err != nil {
		return err
	}
	if err := shared.VerifyPassword(currentPassword, userWithPw.Password); err != nil {
		return domain.ErrInvalidCredentials
	}
	hashed, err := shared.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(userID, hashed)
}
