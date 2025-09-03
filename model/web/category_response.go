package web

type CategoryResponse struct {
	Id   int    `json:"id"`
	CategoryName string `json:"category_name"`
	Description  string `json:"description"`
}
