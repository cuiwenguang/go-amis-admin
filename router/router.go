package router

import (
	"github.com/cuiwenguang/go-amis-admin/config"
	"github.com/gin-gonic/gin"
)

var Router *gin.Engine

func InitRouter() {
	gin.SetMode(config.AppConfig.Server.Mode)
	Router = gin.Default()

	Router.Static("/static", "./amis")

	Router.GET("/api/menu", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": 0,
			"data":   config.AppConfig.Menu.Items,
			"links":  config.AppConfig.Menu.Items,
		})
	})

	Router.NoRoute(func(c *gin.Context) {
		c.File("./amis/index.html")
	})
}

func RegisterModule(prefix string, registerFunc func(*gin.RouterGroup)) {
	if Router == nil {
		InitRouter()
	}

	group := Router.Group(prefix)
	registerFunc(group)
}
