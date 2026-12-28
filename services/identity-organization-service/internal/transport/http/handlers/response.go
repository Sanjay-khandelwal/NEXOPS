package handlers

import (
	"net/http"

	httpresponse "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/transport/http/dto/response"
	"github.com/gin-gonic/gin"
)

func Respond(ctx *gin.Context, statusCode int, message string, data any) {
	ctx.JSON(statusCode, httpresponse.APIResponse{
		Success: statusCode < http.StatusBadRequest,
		Message: message,
		Data:    data,
	})
}
