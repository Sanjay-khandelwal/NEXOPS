package main

import (
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/bootstrap"
	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/config"
	"github.com/gin-gonic/gin"
)

func main() {

	// load config(*ENV)
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load env %v", err)
	}

	//server instance
	server := gin.Default()
	
	//initialized external service & run Server
	 bootstrap.NewApp(&cfg ,server )
}
