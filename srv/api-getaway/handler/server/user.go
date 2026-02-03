package server

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/yuedemo2/srv/api-getaway/pkg"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/basic/config"
	__ "github.com/yuhang-jieke/yuekao/srv/api-getaway/basic/proto"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/handler/request"
)

func Login(c *gin.Context) {
	var form request.Login
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	r, err := config.GoodsClient.Login(c, &__.LoginReq{
		Name:     form.Name,
		Password: form.Password,
		Number:   form.Number,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "登陆失败" + err.Error(),
		})
		return
	}
	handler, err := pkg.TokenHandler(strconv.FormatInt(r.Id, 10))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "生成token失败" + err.Error(),
		})
		return
	}
	config.Rdb.SAdd(context.Background(), "limit:user", handler)
	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"msg":   "登录成功",
		"token": handler,
	})
	return
}
