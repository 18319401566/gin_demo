package main

import (
	"gin_demo2/routers"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	//fmt.Println(LogMiddleware(Sum)(1, 2))
	//return
	//router := gin.Default()
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	routers.InitRouters(router)
	router.Run(":8081") // 默认监听 0.0.0.0:8080
}

func Sum(a, b int) int {
	return a + b
}

func LogMiddleware(num func(a, b int) int) func(a, b int) int {
	return func(a, b int) int {
		log.Println("called middleware")
		return num(a, b)
	}
}
