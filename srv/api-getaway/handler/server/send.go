package server

import (
	"context"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/basic/config"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/handler/request"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/pkg"
)

func SendMsg(c *gin.Context) {
	var form request.Send
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	code := rand.Intn(9000) + 1000
	config.Rdb.Set(context.Background(), "key"+form.Name, code, time.Hour*1)
	_, err := pkg.Send(form.Name, strconv.Itoa(code))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "短信发送失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "短信发送成功",
	})
	return
}
