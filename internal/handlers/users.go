package handlers

import (
	"net/http"
	"strconv"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	ucusers "github.com/asobitagari/gin-by-laravel-engineer/internal/usecases/users"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
)

type UsersHandler struct {
	getUsers   *ucusers.GetUsersUseCase
	getUser    *ucusers.GetUserUseCase
	updateUser *ucusers.UpdateUserUseCase
	deleteUser *ucusers.DeleteUserUseCase
}

func NewUsersHandler(repo domain.UserRepository) *UsersHandler {
	return &UsersHandler{
		getUsers:   ucusers.NewGetUsersUseCase(repo),
		getUser:    ucusers.NewGetUserUseCase(repo),
		updateUser: ucusers.NewUpdateUserUseCase(repo),
		deleteUser: ucusers.NewDeleteUserUseCase(repo),
	}
}

func (h *UsersHandler) Register(rg *gin.RouterGroup, auth, admin gin.HandlerFunc) {
	rg.GET("", h.Index)
	rg.GET("/:id", h.Show)
	rg.PUT("/:id", auth, admin, h.Update)
	rg.DELETE("/:id", auth, admin, h.Delete)
}

func (h *UsersHandler) Index(c *gin.Context) {
	users, err := h.getUsers.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UsersHandler) Show(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	user, err := h.getUser.Execute(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UsersHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req validators.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	user, err := h.updateUser.Execute(uint(id), domain.UpdateUserInput{Name: req.Name, Email: req.Email, IsAdmin: req.IsAdmin})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UsersHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.deleteUser.Execute(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
