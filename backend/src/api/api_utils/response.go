package api_utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"openfm/src/services/apperr"
)

// ErrorResponse: the frontend shows `detail` to the user.
type ErrorResponse struct {
	Detail string `json:"detail"`
}

type StatusResponse struct {
	Status string `json:"status"`
}

type Page[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewPage[T any](items []T, page int, perPage int, total int) Page[T] {
	return Page[T]{
		Items:      items,
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: (total + perPage - 1) / perPage,
	}
}

func SendApiError(c *gin.Context, status int, detail string) {
	c.AbortWithStatusJSON(status, ErrorResponse{Detail: detail})
}

// HandleError answers with 422/404 for the errors made by the client and with
// 500 for all the others (without details).
func HandleError(c *gin.Context, err error) {
	if appError, ok := apperr.As(err); ok {
		status := http.StatusUnprocessableEntity
		if appError.Kind == apperr.KindNotFound {
			status = http.StatusNotFound
		}

		SendApiError(c, status, appError.Message)
		return
	}

	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	SendApiError(c, http.StatusInternalServerError, "Internal server error")
}

func SendStatusOk(c *gin.Context) {
	c.JSON(http.StatusOK, StatusResponse{Status: "ok"})
}

// BindJSON reads a request body, a bad one is answered with 422.
func BindJSON(c *gin.Context, destination any) bool {
	if err := c.ShouldBindJSON(destination); err != nil {
		SendApiError(c, http.StatusUnprocessableEntity, badParamsMessage(err))
		return false
	}

	return true
}

func badParamsMessage(err error) string {
	var typeError *json.UnmarshalTypeError
	if errors.As(err, &typeError) && typeError.Field != "" {
		return fmt.Sprintf("Bad request params: %s must be %s", typeError.Field, typeError.Type)
	}

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) && len(validationErrors) > 0 {
		return fmt.Sprintf("Bad request params: %s is required", validationErrors[0].Field())
	}

	return "Bad request params"
}

// Pagination reads ?page=&per_page= (per_page is limited by maxPerPage).
func Pagination(c *gin.Context, defaultPerPage int, maxPerPage int) (int, int) {
	page, err := strconv.Atoi(c.Query("page"))
	if err != nil || page < 1 {
		page = 1
	}

	perPage, err := strconv.Atoi(c.Query("per_page"))
	if err != nil || perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}

	return page, perPage
}
