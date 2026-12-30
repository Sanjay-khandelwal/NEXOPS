package routes

import (
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterIdentityRoutes(router *gin.RouterGroup, handler *handlers.IdentityHandler) {
	router.GET("/me/organizations", handler.CurrentOrganizations)
	router.POST("/register", handler.Register)
	router.POST("/login", handler.Login)
	router.POST("/refresh", handler.Refresh)
	router.POST("/logout", handler.Logout)
	router.POST("/email/verify", handler.VerifyEmail)
}
