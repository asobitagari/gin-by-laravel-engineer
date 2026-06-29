package handlers

import (
	"net/http"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/domain"
	ucauth "github.com/asobitagari/gin-by-laravel-engineer/internal/usecases/auth"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	login        *ucauth.LoginUseCase
	register     *ucauth.RegisterUseCase
	logout       *ucauth.LogoutUseCase
	refreshToken *ucauth.RefreshTokenUseCase
}

func NewAuthHandler(userRepo domain.UserRepository, refreshTokenRepo domain.RefreshTokenRepository) *AuthHandler {
	return &AuthHandler{
		login:        ucauth.NewLoginUseCase(userRepo, refreshTokenRepo),
		register:     ucauth.NewRegisterUseCase(userRepo),
		logout:       ucauth.NewLogoutUseCase(refreshTokenRepo),
		refreshToken: ucauth.NewRefreshTokenUseCase(refreshTokenRepo),
	}
}

func (h *AuthHandler) Register(rg *gin.RouterGroup) {
	rg.POST("/login", h.Login)
	rg.POST("/register", h.RegisterUser)
	rg.POST("/logout", h.Logout)
	rg.POST("/refresh-token", h.RefreshToken)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req validators.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	out, err := h.login.Execute(ucauth.LoginInput{Email: req.Email, Password: req.Password})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accessToken": out.AccessToken, "refreshToken": out.RefreshToken})
}

func (h *AuthHandler) RegisterUser(c *gin.Context) {
	var req validators.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	user, err := h.register.Execute(ucauth.RegisterInput{Name: req.Name, Email: req.Email, Password: req.Password})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req validators.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	_ = h.logout.Execute(req.Token)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req validators.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	out, err := h.refreshToken.Execute(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"accessToken": out.AccessToken})
}
