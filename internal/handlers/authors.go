package handlers

import (
	"net/http"
	"strconv"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	ucauthors "github.com/asobitagari/gin-by-laravel-engineer/internal/usecases/authors"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
)

type AuthorsHandler struct {
	getAuthors   *ucauthors.GetAuthorsUseCase
	getAuthor    *ucauthors.GetAuthorUseCase
	createAuthor *ucauthors.CreateAuthorUseCase
	updateAuthor *ucauthors.UpdateAuthorUseCase
	deleteAuthor *ucauthors.DeleteAuthorUseCase
}

func NewAuthorsHandler(repo domain.AuthorRepository) *AuthorsHandler {
	return &AuthorsHandler{
		getAuthors:   ucauthors.NewGetAuthorsUseCase(repo),
		getAuthor:    ucauthors.NewGetAuthorUseCase(repo),
		createAuthor: ucauthors.NewCreateAuthorUseCase(repo),
		updateAuthor: ucauthors.NewUpdateAuthorUseCase(repo),
		deleteAuthor: ucauthors.NewDeleteAuthorUseCase(repo),
	}
}

func (h *AuthorsHandler) Register(rg *gin.RouterGroup, auth, admin gin.HandlerFunc) {
	rg.GET("", h.Index)
	rg.GET("/:id", h.Show)
	rg.POST("", auth, admin, h.Create)
	rg.PUT("/:id", auth, admin, h.Update)
	rg.DELETE("/:id", auth, admin, h.Delete)
}

func (h *AuthorsHandler) Index(c *gin.Context) {
	authors, err := h.getAuthors.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, authors)
}

func (h *AuthorsHandler) Show(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	author, err := h.getAuthor.Execute(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, author)
}

func (h *AuthorsHandler) Create(c *gin.Context) {
	var req validators.CreateAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	author, err := h.createAuthor.Execute(domain.CreateAuthorInput{Name: req.Name, Email: req.Email})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusCreated, author)
}

func (h *AuthorsHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req validators.UpdateAuthorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	author, err := h.updateAuthor.Execute(uint(id), domain.UpdateAuthorInput{Name: req.Name, Email: req.Email})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, author)
}

func (h *AuthorsHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.deleteAuthor.Execute(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
