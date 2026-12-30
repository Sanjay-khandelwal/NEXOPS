package http

import (
	"github.com/gin-gonic/gin"
)

func NewRouter(pinger DockerPinger, containers ContainerLister) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", NewHealthHandler(pinger))
	router.GET("/api/v1/containers", NewContainersHandler(containers))
	return router
}
