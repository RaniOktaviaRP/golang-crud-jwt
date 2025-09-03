package controller

import (
	"github.com/julienschmidt/httprouter"
	"net/http"
	"programmerzamannow/belajar-golang-restful-api/helper"
	"programmerzamannow/belajar-golang-restful-api/model/web"
	"programmerzamannow/belajar-golang-restful-api/service"
	"strconv"
)

type CategoryControllerImpl struct {
	CategoryService service.CategoryService
}

func NewCategoryController(categoryService service.CategoryService) CategoryController {
	return &CategoryControllerImpl{
		CategoryService: categoryService,
	}
}

// Create godoc
// @Summary Create a new category
// @Description Create category with given name and description
// @Tags categories
// @Accept json
// @Produce json
// @Param category body web.CategoryCreateRequest true "Category payload"
// @Success 200 {object} web.WebResponse{data=web.CategoryResponse}
// @Security ApiKeyAuth
// @Router /categories [post]
func (controller *CategoryControllerImpl) Create(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	request := web.CategoryCreateRequest{}
	helper.ReadFromRequestBody(r, &request)

	response := controller.CategoryService.Create(r.Context(), request)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   response,
	}

	helper.WriteToResponseBody(w, webResponse)
}

// Update godoc
// @Summary Update category
// @Description Update category by ID including description
// @Tags categories
// @Accept json
// @Produce json
// @Param categoryId path int true "Category ID"
// @Param category body web.CategoryUpdateRequest true "Category payload"
// @Success 200 {object} web.WebResponse{data=web.CategoryResponse}
// @Security ApiKeyAuth
// @Router /categories/{categoryId} [put]
func (controller *CategoryControllerImpl) Update(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	request := web.CategoryUpdateRequest{}
	helper.ReadFromRequestBody(r, &request)

	id, err := strconv.Atoi(ps.ByName("categoryId"))
	helper.PanicIfError(err)
	request.Id = id

	response := controller.CategoryService.Update(r.Context(), request)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   response,
	}

	helper.WriteToResponseBody(w, webResponse)
}

// Delete godoc
// @Summary Delete category
// @Description Delete category by ID
// @Tags categories
// @Produce json
// @Param categoryId path int true "Category ID"
// @Success 200 {object} web.WebResponse
// @Security ApiKeyAuth
// @Router /categories/{categoryId} [delete]
func (controller *CategoryControllerImpl) Delete(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.Atoi(ps.ByName("categoryId"))
	helper.PanicIfError(err)

	controller.CategoryService.Delete(r.Context(), id)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
	}

	helper.WriteToResponseBody(w, webResponse)
}

// FindById godoc
// @Summary Get category by ID
// @Description Get single category including description
// @Tags categories
// @Produce json
// @Param categoryId path int true "Category ID"
// @Success 200 {object} web.WebResponse{data=web.CategoryResponse}
// @Security ApiKeyAuth
// @Router /categories/{categoryId} [get]
func (controller *CategoryControllerImpl) FindById(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	id, err := strconv.Atoi(ps.ByName("categoryId"))
	helper.PanicIfError(err)

	response := controller.CategoryService.FindById(r.Context(), id)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   response,
	}

	helper.WriteToResponseBody(w, webResponse)
}

// FindAll godoc
// @Summary Get all categories with search and pagination
// @Description Get all categories with optional search, page, and limit
// @Tags categories
// @Produce json
// @Param search query string false "Search keyword"
// @Param page query integer false "Page number"
// @Param limit query integer false "Limit per page"
// @Success 200 {object} web.WebResponse{data=[]web.CategoryResponse}
// @Security ApiKeyAuth
// @Router /categories [get]
func (controller *CategoryControllerImpl) FindAll(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	queryParams := r.URL.Query()
	search := queryParams.Get("search")

	page, err := strconv.Atoi(queryParams.Get("page"))
	if err != nil || page <= 0 {
		page = 1
	}

	limit, err := strconv.Atoi(queryParams.Get("limit"))
	if err != nil || limit <= 0 {
		limit = 10
	}

	response := controller.CategoryService.FindAll(r.Context(), search, page, limit)
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   response,
	}

	helper.WriteToResponseBody(w, webResponse)
}

// FindAllNoPagination godoc
// @Summary Get all categories without pagination
// @Description Get all categories without search, page, or limit
// @Tags categories
// @Produce json
// @Success 200 {object} web.WebResponse{data=[]web.CategoryResponse}
// @Security ApiKeyAuth
// @Router /categories/all [get]
func (controller *CategoryControllerImpl) FindAllNoPagination(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	response := controller.CategoryService.FindAllNoPagination(r.Context())
	webResponse := web.WebResponse{
		Code:   200,
		Status: "OK",
		Data:   response,
	}

	helper.WriteToResponseBody(w, webResponse)
}
