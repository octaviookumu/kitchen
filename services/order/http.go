package main

import (
	"log"
	"net/http"

	handler "github.com/octaviookumu/kitchen/services/order/handler/order"
	"github.com/octaviookumu/kitchen/services/order/service"
)

type httpServer struct {
	addr string
}

func NewHttpServer(addr string) *httpServer {
	return &httpServer{addr: addr}
}

func (s *httpServer) Run()error{
	orderService := service.NewOrderService()
	orderHandler := handler.NewHttpOrderHandler(orderService)

	router := http.NewServeMux()
	orderHandler.RegisterRouter(router)

	log.Println("starting server on", s.addr)

	return http.ListenAndServe(s.addr, router)
}