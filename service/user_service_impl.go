package service

import (
	"context"
	"database/sql"
	"programmerzamannow/belajar-golang-restful-api/helper"
	"programmerzamannow/belajar-golang-restful-api/model/domain"
	"programmerzamannow/belajar-golang-restful-api/model/web"
	"programmerzamannow/belajar-golang-restful-api/repository"

	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

type UserServiceImpl struct {
	UserRepository repository.UserRepository
	DB             *sql.DB
}

func NewUserService(userRepository repository.UserRepository, db *sql.DB) UserService {
	return &UserServiceImpl{
		UserRepository: userRepository,
		DB:             db,
	}
}

// register user baru
func (s *UserServiceImpl) Register(ctx context.Context, request web.UserRegisterRequest) web.UserResponse {
	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	helper.PanicIfError(err)

	user := domain.User{
		Username:     request.Username,
		Email:        request.Email,
		PasswordHash: string(hashedPassword), 
		FullName:     request.FullName,
		DivisionId:   3,       // default
		Role:         "Admin", // default
	}

	savedUser := s.UserRepository.Save(ctx, tx, user)

	return web.UserResponse{
		Id:       savedUser.Id,
		Username: savedUser.Username,
		Email:    savedUser.Email,
		FullName: savedUser.FullName,
		Role:     savedUser.Role,
	}
}

// generate JWT
func (s *UserServiceImpl) Login(ctx context.Context, request web.UserLoginRequest) (string, error) {
	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	// cari user berdasarkan email
	user, err := s.UserRepository.FindByEmail(ctx, tx, request.Email)
	if err != nil {
		return "", err
	}

	// cek password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)) // gunakan PasswordHash
	if err != nil {
		return "", err
	}

	// generate token
	claims := jwt.MapClaims{
		"user_id": user.Id,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 1).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	jwtSecret := []byte("rahasia")

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
