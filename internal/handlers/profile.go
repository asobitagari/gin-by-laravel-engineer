package handlers

import (
	"net/http"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	svcprofile "github.com/asobitagari/gin-by-laravel-engineer/internal/services/profile"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	repo           domain.UserRepository
	updateName     *svcprofile.UpdateProfileNameService
	updatePassword *svcprofile.UpdatePasswordService
}

func NewProfileHandler(userRepo domain.UserRepository) *ProfileHandler {
	return &ProfileHandler{
		repo:           userRepo,
		updateName:     svcprofile.NewUpdateProfileNameService(userRepo),
		updatePassword: svcprofile.NewUpdatePasswordService(userRepo),
	}
}

func (h *ProfileHandler) Register(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	rg.Use(auth)
	rg.GET("", h.Show)
	rg.PUT("", h.Update)
	rg.PUT("/password", h.UpdatePassword)
}

func (h *ProfileHandler) Show(c *gin.Context) {
	userID := c.GetUint("userID")
	user, err := h.repo.FindByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *ProfileHandler) Update(c *gin.Context) {
	var req validators.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	user, err := h.updateName.Execute(userID, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *ProfileHandler) UpdatePassword(c *gin.Context) {
	var req validators.UpdatePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	userID := c.GetUint("userID")
	if err := h.updatePassword.Execute(userID, req.CurrentPassword, req.NewPassword); err != nil {
		if err == domain.ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.Status(http.StatusNoContent)
}
