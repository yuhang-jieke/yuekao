package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/yuedemo2/srv/api-getaway/pkg"
)

func TokenCreate(c *gin.Context) {
	token := c.GetHeader("token")
	createToken, err := pkg.CreateToken(token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "刷新token失败" + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"msg":   "刷新token成功",
		"token": createToken,
	})
	return
}
