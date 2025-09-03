package controller

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"programmerzamannow/belajar-golang-restful-api/helper"
	"programmerzamannow/belajar-golang-restful-api/model/web"
)

var jwtSecret = []byte("rahasia")

// LoginHandler untuk autentikasi user dan menghasilkan JWT token
// @Summary Login user
// @Tags auth
// @Accept application/x-www-form-urlencoded
// @Produce json
// @Param username formData string true "Username"
// @Param password formData string true "Password"
// @Success 200 {object} web.WebResponse
// @Failure 401 {object} web.WebResponse
// @Router /login [post]
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username != "admin" || password != "123" {
		helper.WriteUnauthorized(w, "Username/password salah")
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"role":     "Admin",
		"exp":      time.Now().Add(time.Hour * 1).Unix(), // expired 1 jam
	})

	tokenString, err := token.SignedString(jwtSecret)
	helper.PanicIfError(err)

	response := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data: map[string]string{
			"token": tokenString,
		},
	}

	helper.WriteToResponseBody(w, response)
}
