package domain

type Category struct {
	Id           int    `db:"id"`
	CategoryName string `db:"category_name"`
	Description  string `db:"description"`

}
