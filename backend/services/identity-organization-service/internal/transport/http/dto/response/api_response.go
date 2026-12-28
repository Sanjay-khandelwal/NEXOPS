package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

func Respond(ctx *gin.Context, statusCode int, message string, data any) {
	ctx.JSON(statusCode, APIResponse{
		Success: statusCode < http.StatusBadRequest,
		Message: message,
		Data:    data,
	})
}
