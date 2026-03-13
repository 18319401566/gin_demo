package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetV2(c *gin.Context) {
	info, _ := c.Get("auth_info")
	c.JSON(http.StatusOK, gin.H{
		"info": info,
	})
}

func PostV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":   http.StatusOK,
		"method": c.Request.Method,
		"url":    c.Request.URL.String(),
	})
}
