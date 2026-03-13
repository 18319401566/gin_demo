package routers

import (
	"gin_demo2/user"

	"github.com/gin-gonic/gin"
)

func InitUserRouters(group *gin.RouterGroup) {
	v1 := group.Group("/v1")
	{
		v1.GET("/user/:id", user.Get)
		v1.POST("/user", user.Post)
	}

	v2 := group.Group("/v2")
	{
		v2.GET("/user/:id", user.GetV2)
		v2.POST("/user", user.PostV2)
	}
}
