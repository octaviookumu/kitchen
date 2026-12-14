package main

import (
	"log"
	"net"

	handler "github.com/octaviookumu/kitchen/services/order/handler/order"
	"github.com/octaviookumu/kitchen/services/order/service"
	"google.golang.org/grpc"
)

type gRPCServer struct {
	addr string
}

// Returning a pointer becomes useful when you want methods to modify the original struct, avoid copying it
func NewGRPCServer(addr string) *gRPCServer {
	return &gRPCServer{addr: addr}
}

func (s *gRPCServer) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	// register our grpc services
	orderService := service.NewOrderService()
	handler.NewOrderGRPCHandler(grpcServer, orderService)

	log.Println("starting grpc server on", s.addr)

	return grpcServer.Serve(lis)
}
