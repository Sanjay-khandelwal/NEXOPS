package routes

import (
	"net/http"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/interfaces/http/handler"
	"github.com/gin-gonic/gin"
)

func New(emailService *application.EmailService) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		if emailService == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		handler.Health(c)
	})
	return router
}
