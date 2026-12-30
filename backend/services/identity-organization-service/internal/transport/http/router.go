package http

import (
	stdhttp "net/http"

	appidentity "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/application/identity"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/handlers"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/transport/http/routes"
	"github.com/gin-gonic/gin"
)

func NewRouter(
	authService appidentity.AuthService,
	organizationService *appidentity.OrganizationMembershipService,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(stdhttp.StatusOK, gin.H{"status": "ok"})
	})
	routes.RegisterIdentityRoutes(
		router.Group("/api/v1/identity"),
		handlers.NewIdentityHandler(authService, organizationService),
	)
	return router
}
