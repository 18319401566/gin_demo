package routers

import (
	"gin_demo2/login"

	"github.com/gin-gonic/gin"
)

func InitLoginRouters(group *gin.RouterGroup) {
	v1 := group.Group("/v1")
	{
		v1.GET("/login", login.Login)
	}
}
