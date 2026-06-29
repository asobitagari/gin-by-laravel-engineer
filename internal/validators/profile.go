package validators

type UpdateProfileRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
}

type UpdatePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required,min=1"`
	NewPassword     string `json:"newPassword" binding:"required,min=8"`
}
