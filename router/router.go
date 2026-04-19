package router

import (
	"github.com/gin-gonic/gin"
	"github.com/cuiwenguang/go-amis-admin/config"
)

var Router *gin.Engine

func InitRouter() {
	gin.SetMode(config.AppConfig.Server.Mode)
	Router = gin.Default()
	
	Router.Static("/amis", "./amis")
	
	Router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/amis/")
	})
	
	Router.GET("/api/menu", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": 0,
			"data":   config.AppConfig.Menu.Items,
		})
	})
}

func RegisterModule(prefix string, registerFunc func(*gin.RouterGroup)) {
	if Router == nil {
		InitRouter()
	}
	
	group := Router.Group(prefix)
	registerFunc(group)
}
