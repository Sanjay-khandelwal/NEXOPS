package routes

import (
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/interfaces/http/handler"
	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", handler.Health)
	return router
}
