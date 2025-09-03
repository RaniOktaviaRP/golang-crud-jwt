package helper 

import (
	"programmerzamannow/belajar-golang-restful-api/model/domain"
	"programmerzamannow/belajar-golang-restful-api/model/web"
)

func ToUserResponse(user domain.User) web.UserResponse {
	return web.UserResponse{
		Id:       user.Id,
		Username: user.Username,
		FullName: user.FullName,
		DivisionId: user.DivisionId,
		Role:     user.Role,
	}
}