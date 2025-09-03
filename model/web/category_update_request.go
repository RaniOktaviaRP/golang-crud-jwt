package web

type CategoryUpdateRequest struct {
	Id           int    `validate:"required"`
	CategoryName string `validate:"required,max=200,min=1" json:"category_name"`
	Description  string `validate:"required" json:"description"`
}

