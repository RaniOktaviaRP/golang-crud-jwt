package controller

import (
	"encoding/json"
	"net/http"

	"github.com/julienschmidt/httprouter"

	"programmerzamannow/belajar-golang-restful-api/model/web"
	"programmerzamannow/belajar-golang-restful-api/service"
)

type UserController struct {
	UserService service.UserService
}

func NewUserController(userService service.UserService) UserController {
	return UserController{UserService: userService}
}

// Register user baru
// @Summary Register user
// @Tags users
// @Accept json
// @Produce json
// @Param request body web.UserRegisterRequest true "User register"
// @Success 200 {object} web.WebResponse
// @Router /users [post]
func (c *UserController) Register(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req web.UserRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res := c.UserService.Register(r.Context(), req)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   res,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(webResponse)
}

// Login
// @Summary Login user
// @Tags users
// @Accept json
// @Produce json
// @Param request body web.UserLoginRequest true "User login"
// @Success 200 {object} web.WebResponse
// @Router /login [post]
func (c *UserController) Login(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var req web.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	token, err := c.UserService.Login(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   token,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(webResponse)
}
