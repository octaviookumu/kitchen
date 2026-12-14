package service

import (
	"context"

	orders "github.com/octaviookumu/kitchen/services/common/genproto/order"
)

// will hold the business logic

var ordersDb = make([]*orders.Order, 0)

type OrderService struct {
	// store: here you could have the dependency injection of the store
}

func NewOrderService() *OrderService {
	return &OrderService{}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *orders.Order) error {
	ordersDb = append(ordersDb, order)
	return nil
}
