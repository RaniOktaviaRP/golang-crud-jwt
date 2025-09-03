package repository

import (
    "context"
    "database/sql"
    "programmerzamannow/belajar-golang-restful-api/model/domain"
)

type UserRepository interface {
    Save(ctx context.Context, tx *sql.Tx, user domain.User) domain.User
    FindByEmail(ctx context.Context, tx *sql.Tx, email string) (domain.User, error) // login pakai email
    FindById(ctx context.Context, tx *sql.Tx, userId int64) (domain.User, error)
}
