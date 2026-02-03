package config

import (
	"github.com/redis/go-redis/v9"
	__ "github.com/yuhang-jieke/yuekao/srv/api-getaway/basic/proto"
)

var (
	GoodsClient __.GoodsClient
	Rdb         *redis.Client
)
