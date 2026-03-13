package routers

import (
	"gin_demo2/middleware"

	"github.com/gin-gonic/gin"
)

func InitRouters(r *gin.Engine) {
	api := r.Group("/api")
	api.Use(middleware.Cors(), middleware.Auth())
	//初始化课程路由
	InitCourseRouters(api)
	//初始化用户路由
	InitUserRouters(api)

	//不需要鉴权
	notAuthApi := r.Group("/api")
	notAuthApi.Use(middleware.Cors())
	//初始化登录路由
	InitLoginRouters(notAuthApi)
}
