package app

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	httpSwagger "github.com/swaggo/http-swagger"

	"programmerzamannow/belajar-golang-restful-api/controller"
	"programmerzamannow/belajar-golang-restful-api/middleware"
)

func WrapHandlerWithHttprouter(handler http.Handler) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		handler.ServeHTTP(w, r)
	}
}

func WrapHandlerWithJWT(handler httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			handler(w, r, ps)
		})
		middleware.JWTAuth(h).ServeHTTP(w, r)
	}
}

func NewRouter(categoryController controller.CategoryController, userController controller.UserController) *httprouter.Router {
	router := httprouter.New()

	router.POST("/api/users", userController.Register)
	router.POST("/api/login", userController.Login)

	router.GET("/api/categories/all", WrapHandlerWithJWT(categoryController.FindAllNoPagination))
	router.GET("/api/categories", WrapHandlerWithJWT(categoryController.FindAll))
	router.POST("/api/categories", WrapHandlerWithJWT(categoryController.Create))
	router.PUT("/api/categories/:categoryId", WrapHandlerWithJWT(categoryController.Update))
	router.DELETE("/api/categories/:categoryId", WrapHandlerWithJWT(categoryController.Delete))

	// swagger docs
	router.GET("/swagger/*any", WrapHandlerWithHttprouter(middleware.CORS(httpSwagger.Handler(
    httpSwagger.URL("http://localhost:3000/swagger/doc.json"),
))))

	return router
}
