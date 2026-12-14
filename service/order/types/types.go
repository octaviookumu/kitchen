package types

import (
	"context"

	orders "github.com/octaviookumu/kitchen/service/common/genproto/order"
)

type OrderService interface {
	CreateOrder(context.Context, *orders.Order) error
}
