package service

import (
	"context"
	"programmerzamannow/belajar-golang-restful-api/model/web"
)

type UserService interface {
	Register(ctx context.Context, request web.UserRegisterRequest) web.UserResponse
	Login(ctx context.Context, request web.UserLoginRequest) (string, error)
}
