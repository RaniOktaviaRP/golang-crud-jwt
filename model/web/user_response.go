package web

type UserResponse struct {
	Id       int64  `json:"id"`
	Email string `json:"email"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	DivisionId int64 `json:"division_id"`
	Role     string `json:"role"`
	Password string `json:"password"`
}