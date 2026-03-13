package routers

import (
	"gin_demo2/course"

	"github.com/gin-gonic/gin"
)

func InitCourseRouters(group *gin.RouterGroup) {
	v1 := group.Group("/v1")
	{
		v1.GET("/course/:id", course.GET)
		v1.POST("/course", course.POST)
		v1.PUT("/course", course.PUT)
		v1.DELETE("/course", course.DELETE)
	}
}
