package validators

type CreateBookRequest struct {
	Title    string `json:"title" binding:"required,min=1"`
	AuthorID uint   `json:"authorId" binding:"required,min=1"`
	Price    int    `json:"price" binding:"required,min=1"`
}

type UpdateBookRequest struct {
	Title    string `json:"title" binding:"required,min=1"`
	AuthorID uint   `json:"authorId" binding:"required,min=1"`
	Price    int    `json:"price" binding:"required,min=1"`
}
