package main

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	_ "github.com/lib/pq"

	"programmerzamannow/belajar-golang-restful-api/app"
	"programmerzamannow/belajar-golang-restful-api/controller"
	"programmerzamannow/belajar-golang-restful-api/helper"
	"programmerzamannow/belajar-golang-restful-api/middleware"
	"programmerzamannow/belajar-golang-restful-api/repository"
	"programmerzamannow/belajar-golang-restful-api/service"

	_ "programmerzamannow/belajar-golang-restful-api/docs" // wajib import docs
)

// @title Category API
// @version 1.0
// @description This is a sample server for managing categories with PostgreSQL.
// @host localhost:3000
// @BasePath /api

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
func main() {
	db := app.NewDB()
	validate := validator.New()


	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validate)
	categoryController := controller.NewCategoryController(categoryService)

	userRepository := repository.NewUserRepository()
	userService := service.NewUserService(userRepository, db) 
	userController := controller.NewUserController(userService)

	router := app.NewRouter(categoryController, userController)

	server := &http.Server{
		Addr:    "localhost:3000",
		Handler: middleware.CORS(router), 
	}

	helper.PanicIfError(server.ListenAndServe())
}
