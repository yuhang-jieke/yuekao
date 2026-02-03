package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/basic/config"
	__ "github.com/yuhang-jieke/yuekao/srv/api-getaway/basic/proto"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/handler/request"
	"github.com/yuhang-jieke/yuekao/srv/user-server/basic/inits"
)

func Goods(c *gin.Context) {
	var form request.Goods
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数不正确",
		})
		return
	}
	resule, _ := config.Rdb.Get(context.Background(), "key"+form.Name).Result()
	if form.Name == resule {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "该商品已经添加",
		})
		return
	}
	_, err := config.GoodsClient.GoodsAdd(c, &__.GoodsAddReq{
		Name:  form.Name,
		Price: form.Price,
		Num:   int64(form.Num),
	})
	go func() {
		var goodsmap = map[string]interface{}{
			"name":  form.Name,
			"price": form.Price,
			"num":   form.Num,
		}
		_, err = inits.ElasticClient.Index().Index("goodsmap").BodyJson(goodsmap).Do(context.Background())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "es数据同步失败",
			})
			return
		}
	}()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "商品添加失败",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "商品添加成功",
	})
	return
}
