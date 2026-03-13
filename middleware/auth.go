package middleware

import (
	"gin_demo2/jwt_plugin"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		//权限校验
		access_token := c.Request.Header.Get("access_token")
		data := &jwt_plugin.Data{}
		err := jwt_plugin.Verify(access_token, data)
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "身份认证失败",
			})
			c.Abort()
		}
		c.Set("auth_info", data)
		c.Next()
	}
}
