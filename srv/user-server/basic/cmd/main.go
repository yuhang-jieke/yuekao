package main

import (
	"flag"
	"fmt"
	"log"
	"net"

	_ "github.com/yuhang-jieke/yuekao/srv/user-server/basic/inits"
	__ "github.com/yuhang-jieke/yuekao/srv/user-server/handler/proto"
	"github.com/yuhang-jieke/yuekao/srv/user-server/handler/server"
	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 8081, "The server port")
)

// server is used to implement helloworld.GreeterServer.

func main() {
	//pkg.GetPrice()

	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	__.RegisterGoodsServer(s, &server.Server{})
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
