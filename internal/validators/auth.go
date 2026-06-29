package validators

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=1"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=1,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type LogoutRequest struct {
	Token string `json:"token" binding:"required,min=1"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required,min=1"`
}
