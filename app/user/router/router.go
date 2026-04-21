package router

import (
	"github.com/cuiwenguang/go-amis-admin/app/user/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	userGroup := r.Group("/user")
	{
		userGroup.GET("", controllers.GetUserList)
		userGroup.GET("/:id", controllers.GetUser)
		userGroup.POST("", controllers.CreateUser)
		userGroup.PUT("/:id", controllers.UpdateUser)
		userGroup.DELETE("/:id", controllers.DeleteUser)
	}
}
