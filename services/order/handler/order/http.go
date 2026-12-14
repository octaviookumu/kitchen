package handler

import (
	"net/http"

	orders "github.com/octaviookumu/kitchen/services/common/genproto/order"
	"github.com/octaviookumu/kitchen/services/common/util"
	"github.com/octaviookumu/kitchen/services/order/types"
)

type OrderHttpHandler struct {
	OrderService types.OrderService
}

func NewHttpOrderHandler(orderService types.OrderService) *OrderHttpHandler {
	return &OrderHttpHandler{OrderService: orderService}
}

func (h *OrderHttpHandler) RegisterRouter(router *http.ServeMux) {
	router.HandleFunc("POST /orders", h.CreateOrder)
}

func (h *OrderHttpHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req orders.CreateOrderRequest
	err := util.ParseJSON(r, &req)
	if err != nil {
		util.WriteError(w, http.StatusBadRequest, err)
		return
	}

	order := &orders.Order{
		OrderId:    42,
		CustomerId: req.GetCustomerId(),
		ProductId:  req.GetProductId(),
		Quantity:   req.GetQuantity(),
	}

	err = h.OrderService.CreateOrder(r.Context(), order)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	res := &orders.CreateOrderResponse{Status: "success"}
	util.WriteJSON(w, http.StatusOK, res)
}
