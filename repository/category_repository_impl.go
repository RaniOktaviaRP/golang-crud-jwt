package repository

import (
	"context"
	"database/sql"
	"time"

	"programmerzamannow/belajar-golang-restful-api/helper"
	"programmerzamannow/belajar-golang-restful-api/model/domain"
)

type CategoryRepositoryImpl struct{}

func NewCategoryRepository() CategoryRepository {
	return &CategoryRepositoryImpl{}
}

// simpan category baru
func (r *CategoryRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	SQL := "INSERT INTO categories(category_name, description) VALUES($1, $2) RETURNING id"
	err := tx.QueryRowContext(ctx, SQL, category.CategoryName, category.Description).Scan(&category.Id)
	helper.PanicIfError(err)
	return category
}

// update category
func (r *CategoryRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, category domain.Category) domain.Category {
	SQL := "UPDATE categories SET category_name = $1, description = $2 WHERE id = $3"
	_, err := tx.ExecContext(ctx, SQL, category.CategoryName, category.Description, category.Id)
	helper.PanicIfError(err)
	return category
}

// soft delete category
func (r *CategoryRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, category domain.Category) {
	SQL := "UPDATE categories SET deleted_at = $1 WHERE id = $2"
	_, err := tx.ExecContext(ctx, SQL, time.Now(), category.Id)
	helper.PanicIfError(err)
}

// ambil category berdasarkan id, hanya yang belum dihapus
func (r *CategoryRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, categoryId int) (domain.Category, error) {
	SQL := "SELECT id, category_name, description FROM categories WHERE id = $1 AND deleted_at IS NULL"
	row := tx.QueryRowContext(ctx, SQL, categoryId)

	category := domain.Category{}
	err := row.Scan(&category.Id, &category.CategoryName, &category.Description)
	if err != nil {
		return domain.Category{}, err
	}
	return category, nil
}

// ambil kategori dengan search + pagination
func (r *CategoryRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx, search string, page, limit int) []domain.Category {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	SQL := "SELECT id, category_name, description FROM categories WHERE category_name LIKE $1 AND deleted_at IS NULL LIMIT $2 OFFSET $3"
	rows, err := tx.QueryContext(ctx, SQL, "%"+search+"%", limit, offset)
	helper.PanicIfError(err)
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		category := domain.Category{}
		err := rows.Scan(&category.Id, &category.CategoryName, &category.Description)
		helper.PanicIfError(err)
		categories = append(categories, category)
	}
	return categories
}

// ambil semua kategori tanpa filter/pagination
func (r *CategoryRepositoryImpl) FindAllNoPagination(ctx context.Context, tx *sql.Tx) []domain.Category {
	SQL := "SELECT id, category_name, description FROM categories WHERE deleted_at IS NULL"
	rows, err := tx.QueryContext(ctx, SQL)
	helper.PanicIfError(err)
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		category := domain.Category{}
		err := rows.Scan(&category.Id, &category.CategoryName, &category.Description)
		helper.PanicIfError(err)
		categories = append(categories, category)
	}
	return categories
}


