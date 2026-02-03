package server

import (
	"context"
	"errors"

	"github.com/yuhang-jieke/yuekao/srv/user-server/basic/config"
	__ "github.com/yuhang-jieke/yuekao/srv/user-server/handler/proto"
	"github.com/yuhang-jieke/yuekao/srv/user-server/model"
)

type Server struct {
	__.UnimplementedGoodsServer
}

// SayHello implements helloworld.GreeterServer
func (s *Server) Login(_ context.Context, in *__.LoginReq) (*__.LoginResp, error) {
	var user model.User
	if err := user.FindName(config.DB, in.Name); err != nil {
		return nil, errors.New("用户还没有注册")
	}
	if in.Password != user.Password {
		return nil, errors.New("用户密码不正确")
	}
	result, _ := config.Rdb.Get(context.Background(), "key"+in.Name).Result()
	if in.Number != result {
		return nil, errors.New("验证码不正确")
	}
	return &__.LoginResp{
		Id: int64(user.ID),
	}, nil
}
func (s *Server) GoodsAdd(_ context.Context, in *__.GoodsAddReq) (*__.GoodsAddResp, error) {
	goods := model.Goodss{
		Name:  in.Name,
		Price: float64(in.Price),
		Num:   int(in.Num),
	}
	if err := goods.GoodsAdd(config.DB); err != nil {
		return nil, errors.New("添加失败")
	}
	config.Rdb.Set(context.Background(), "key"+in.Name, in.Name, 0)
	return &__.GoodsAddResp{
		Message: "添加成功",
	}, nil
}
