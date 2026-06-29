package validators

type CreateAuthorRequest struct {
	Name  string  `json:"name" binding:"required,min=1,max=100"`
	Email *string `json:"email" binding:"omitempty,email"`
}

type UpdateAuthorRequest struct {
	Name  string  `json:"name" binding:"required,min=1,max=100"`
	Email *string `json:"email" binding:"omitempty,email"`
}
