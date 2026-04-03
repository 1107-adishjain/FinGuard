package controllers

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details"`
}

func writeError(c *gin.Context, status int, message, details string) {
	c.JSON(status, ErrorResponse{
		Error:   message,
		Details: details,
	})
}

func validationDetails(err error) string {
	if err == nil {
		return ""
	}

	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		parts := make([]string, 0, len(validationErrors))
		for _, ve := range validationErrors {
			parts = append(parts, ve.Field()+" failed on '"+ve.Tag()+"'")
		}
		return strings.Join(parts, "; ")
	}

	return err.Error()
}
