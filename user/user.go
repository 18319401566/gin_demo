package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Get(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":   http.StatusOK,
		"method": c.Request.Method,
		"url":    c.Request.URL.String(),
	})
}

func Post(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":   http.StatusOK,
		"method": c.Request.Method,
		"url":    c.Request.URL.String(),
	})
}
