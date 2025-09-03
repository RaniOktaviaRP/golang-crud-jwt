package web

type CategoryCreateRequest struct {
	CategoryName string `validate:"required,min=1,max=100" json:"category_name"`
	Description  string `validate:"required" json:"description"`
}
