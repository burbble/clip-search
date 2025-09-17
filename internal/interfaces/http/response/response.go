package response

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	domainErrors "github.com/burbble/clip-search/internal/domain/errors"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Response struct {
	Data       interface{}     `json:"data,omitempty"`
	Pagination *Pagination     `json:"pagination,omitempty"`
	Errors     []ErrorResponse `json:"errors,omitempty"`
}

type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total"`
}

type ErrorResponse struct {
	Status int         `json:"status"`
	Code   string      `json:"code"`
	Detail string      `json:"detail"`
	Meta   interface{} `json:"meta,omitempty"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Data: data,
	})
}

func SuccessWithPagination(c *gin.Context, data interface{}, pagination *Pagination) {
	c.JSON(http.StatusOK, Response{
		Data:       data,
		Pagination: pagination,
	})
}

func MultipleError(c *gin.Context, err error) {
	var domainErr *domainErrors.DomainError
	if errors.As(err, &domainErr) {
		c.JSON(domainErr.Status, Response{
			Errors: []ErrorResponse{{
				Status: domainErr.Status,
				Code:   domainErr.Code,
				Detail: domainErr.Detail,
				Meta:   domainErr.Meta,
			}},
		})
		return
	}

	c.JSON(http.StatusInternalServerError, Response{
		Errors: []ErrorResponse{{
			Status: http.StatusInternalServerError,
			Code:   "INTERNAL_SERVER_ERROR",
			Detail: "Internal server error",
		}},
	})
}

func Error(c *gin.Context, err error) {
	if ve, ok := err.(validator.ValidationErrors); ok {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Code:   "VALIDATION_ERROR",
			Detail: "Invalid request parameters",
			Meta:   ve.Error(),
		})
		return
	}

	var domainErr *domainErrors.DomainError
	if errors.As(err, &domainErr) {
		c.JSON(domainErr.Status, ErrorResponse{
			Status: domainErr.Status,
			Code:   domainErr.Code,
			Detail: domainErr.Detail,
			Meta:   domainErr.Meta,
		})
		return
	}

	var syntaxErr *json.SyntaxError
	var unmarshalTypeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &unmarshalTypeErr) || err == io.EOF {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Code:   "INVALID_REQUEST_BODY",
			Detail: "Invalid request body",
		})
		return
	}

	c.JSON(http.StatusInternalServerError, ErrorResponse{
		Status: http.StatusInternalServerError,
		Code:   "INTERNAL_SERVER_ERROR",
		Detail: "Internal server error",
	})
}
