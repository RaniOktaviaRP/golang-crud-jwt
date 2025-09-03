package domain

type User struct {
    Id           int64  `json:"id"`
    Username     string `json:"username"`
    PasswordHash string `json:"password_hash"` 
    FullName     string `json:"full_name"`
    DivisionId   int64  `json:"division_id"`
    Role         string `json:"role"`
    Email        string `json:"email"`
}
