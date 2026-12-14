package handler

import (
	"context"

	orders "github.com/octaviookumu/kitchen/services/common/genproto/order"
	"github.com/octaviookumu/kitchen/services/order/types"
	"google.golang.org/grpc"
)

// Go lets a struct contain values of different types, so you can combine both here.
type OrderGRPCHandler struct {
	OrderService                           types.OrderService // interface field
	orders.UnimplementedOrderServiceServer                    // struct
}

func NewOrderGRPCHandler(grpc *grpc.Server, orderService types.OrderService) {
	gRPCHandler := &OrderGRPCHandler{
		OrderService: orderService,
	}

	// register the OrderServiceServer
	orders.RegisterOrderServiceServer(grpc, gRPCHandler)
}

func (h *OrderGRPCHandler) CreateOrder(ctx context.Context, req *orders.CreateOrderRequest) (*orders.CreateOrderResponse, error) {
	order := &orders.Order{
		OrderId:    1,
		CustomerId: 2,
		ProductId:  3,
		Quantity:   10,
	}

	err := h.OrderService.CreateOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	res := &orders.CreateOrderResponse{
		Status: "success",
	}

	return res, nil
}
