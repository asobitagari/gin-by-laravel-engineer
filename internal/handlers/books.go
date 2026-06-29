package handlers

import (
	"net/http"
	"strconv"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	ucbooks "github.com/asobitagari/gin-by-laravel-engineer/internal/usecases/books"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
)

type BooksHandler struct {
	getBooks   *ucbooks.GetBooksUseCase
	getBook    *ucbooks.GetBookUseCase
	createBook *ucbooks.CreateBookUseCase
	updateBook *ucbooks.UpdateBookUseCase
	deleteBook *ucbooks.DeleteBookUseCase
}

func NewBooksHandler(repo domain.BookRepository) *BooksHandler {
	return &BooksHandler{
		getBooks:   ucbooks.NewGetBooksUseCase(repo),
		getBook:    ucbooks.NewGetBookUseCase(repo),
		createBook: ucbooks.NewCreateBookUseCase(repo),
		updateBook: ucbooks.NewUpdateBookUseCase(repo),
		deleteBook: ucbooks.NewDeleteBookUseCase(repo),
	}
}

func (h *BooksHandler) Register(rg *gin.RouterGroup, auth, admin gin.HandlerFunc) {
	rg.GET("", h.Index)
	rg.GET("/:id", h.Show)
	rg.POST("", auth, admin, h.Create)
	rg.PUT("/:id", auth, admin, h.Update)
	rg.DELETE("/:id", auth, admin, h.Delete)
}

func (h *BooksHandler) Index(c *gin.Context) {
	books, err := h.getBooks.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *BooksHandler) Show(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	book, err := h.getBook.Execute(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, book)
}

func (h *BooksHandler) Create(c *gin.Context) {
	var req validators.CreateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	book, err := h.createBook.Execute(domain.CreateBookInput{Title: req.Title, AuthorID: req.AuthorID, Price: req.Price})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusCreated, book)
}

func (h *BooksHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req validators.UpdateBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	book, err := h.updateBook.Execute(uint(id), domain.UpdateBookInput{Title: req.Title, AuthorID: req.AuthorID, Price: req.Price})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, book)
}

func (h *BooksHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.deleteBook.Execute(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
