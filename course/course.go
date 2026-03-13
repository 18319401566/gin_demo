package course

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type course struct {
	Name     string `form:"name" json:"name" binding:"required"`
	Teacher  string `form:"teacher" json:"teacher" binding:"required"`
	Duration string `form:"duration" json:"duration" binding:"required"`
}

func GET(c *gin.Context) {
	id := c.Param("id")

	c.JSON(http.StatusOK, gin.H{"id": id})
}

func POST(c *gin.Context) {
	req := &course{}
	err := c.ShouldBind(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//c.JSON(http.StatusOK, req)
	out := &AddCourseResponse{
		Name:     req.Name,
		Teacher:  req.Teacher,
		Duration: req.Duration,
	}
	c.ProtoBuf(http.StatusOK, out)
}

func PUT(c *gin.Context) {
	req := &course{}
	err := c.BindJSON(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, req)
}

func DELETE(c *gin.Context) {
	id := c.Query("id")
	c.JSON(http.StatusOK, gin.H{"id": id})
}
