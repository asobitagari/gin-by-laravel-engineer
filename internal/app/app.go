package app

import (
	"log"
	"os"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/handlers"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/infrastructure/repositories"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/middlewares"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func NewRouter(database *gorm.DB) *gin.Engine {
	userRepo := repositories.NewGormUserRepository(database)
	authorRepo := repositories.NewGormAuthorRepository(database)
	bookRepo := repositories.NewGormBookRepository(database)
	refreshTokenRepo := repositories.NewGormRefreshTokenRepository(database)

	auth := middlewares.AuthMiddleware()
	admin := middlewares.AdminMiddleware(userRepo)

	r := gin.Default()
	api := r.Group("/api")

	handlers.NewAuthHandler(userRepo, refreshTokenRepo).Register(api.Group("/auth"))
	handlers.NewProfileHandler(userRepo).Register(api.Group("/profile"), auth)
	handlers.NewAuthorsHandler(authorRepo).Register(api.Group("/authors"), auth, admin)
	handlers.NewBooksHandler(bookRepo).Register(api.Group("/books"), auth, admin)
	handlers.NewUsersHandler(userRepo).Register(api.Group("/users"), auth, admin)

	return r
}

func Run() {
	_ = godotenv.Load()

	database, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(database); err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := NewRouter(database).Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
