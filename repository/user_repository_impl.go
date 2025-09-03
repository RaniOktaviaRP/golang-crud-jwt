package repository

import (
    "context"
    "database/sql"
    "errors"
    "programmerzamannow/belajar-golang-restful-api/helper"
    "programmerzamannow/belajar-golang-restful-api/model/domain"
)

type UserRepositoryImpl struct{}

func NewUserRepository() UserRepository {
    return &UserRepositoryImpl{}
}

func (r *UserRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, user domain.User) domain.User {
    SQL := "INSERT INTO users(username, password_hash, full_name, email, division_id, role) VALUES($1, $2, $3, $4, $5, $6) RETURNING id"
    err := tx.QueryRowContext(ctx, SQL, user.Username, user.PasswordHash, user.FullName, user.Email, user.DivisionId, user.Role).Scan(&user.Id)
    helper.PanicIfError(err)
    return user
}

func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, tx *sql.Tx, username string) (domain.User, error) {
    SQL := "SELECT id, username, password_hash, full_name, email, division_id, role FROM users WHERE username = $1"
    row := tx.QueryRowContext(ctx, SQL, username)

    user := domain.User{}
    err := row.Scan(&user.Id, &user.Username, &user.PasswordHash, &user.FullName, &user.Email, &user.DivisionId, &user.Role)
    if err != nil {
        if err == sql.ErrNoRows {
            return user, errors.New("user not found")
        }
        return user, err
    }
    return user, nil
}

func (r *UserRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, userId int64) (domain.User, error) {
    SQL := "SELECT id, username, password_hash, full_name, email, division_id, role FROM users WHERE id = $1"
    row := tx.QueryRowContext(ctx, SQL, userId)

    user := domain.User{}
    err := row.Scan(&user.Id, &user.Username, &user.PasswordHash, &user.FullName, &user.Email, &user.DivisionId, &user.Role)
    if err != nil {
        if err == sql.ErrNoRows {
            return user, errors.New("user not found")
        }
        return user, err
    }
    return user, nil
}

func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, tx *sql.Tx, email string) (domain.User, error) {
    SQL := "SELECT id, username, password_hash, full_name, email, division_id, role FROM users WHERE email = $1"
    row := tx.QueryRowContext(ctx, SQL, email)

    user := domain.User{}
    err := row.Scan(&user.Id, &user.Username, &user.PasswordHash, &user.FullName, &user.Email, &user.DivisionId, &user.Role)
    if err != nil {
        return domain.User{}, err
    }
    return user, nil
}
