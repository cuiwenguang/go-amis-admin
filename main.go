package main

import (
	"fmt"
	"log"

	"github.com/cuiwenguang/go-amis-admin/app/user/models"
	userRouter "github.com/cuiwenguang/go-amis-admin/app/user/router"
	"github.com/cuiwenguang/go-amis-admin/config"
	"github.com/cuiwenguang/go-amis-admin/database"
	"github.com/cuiwenguang/go-amis-admin/router"
)

func main() {
	if err := config.LoadConfig(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := database.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	router.InitRouter()

	router.RegisterModule("/api", userRouter.RegisterRoutes)

	addr := fmt.Sprintf(":%d", config.AppConfig.Server.Port)
	log.Printf("Server starting on %s...", addr)
	log.Printf("Amis Admin available at: http://localhost%s/amis/", addr)

	if err := router.Router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
