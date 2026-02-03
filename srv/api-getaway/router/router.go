package router

import (
	"github.com/gin-gonic/gin"
	middleware2 "github.com/yuhang-jieke/yuedemo2/srv/api-getaway/middleware"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/handler/server"
	"github.com/yuhang-jieke/yuekao/srv/api-getaway/middleware"
)

func Router() *gin.Engine {
	r := gin.Default()
	r.POST("/send", server.SendMsg)
	r.POST("/login", server.Login)
	r.POST("/token", server.TokenCreate)
	r.POST("/upload", middleware2.AuthToken2(), server.Upload)
	r.POST("/goods", middleware.AuthTokenc(), server.Goods)
	return r
}
