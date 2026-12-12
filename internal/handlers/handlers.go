package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"pizza/internal/services"
)

type OrderHandler struct {
	srv services.OrderService
}

func NewOrderHandler(srv services.OrderService) *OrderHandler {
	return &OrderHandler{
		srv: srv,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{
			"error": "invalid order request",
		})
		return
	}

	id, err := h.srv.Create(req.Order)
	if err != nil && id != 0 {
		log.Printf("Order %d: %v", id, err)
		jsonResponse(w, http.StatusServiceUnavailable, map[string]any{
			"id":    id,
			"error": "could not confirm order submission",
		})
		return
	}

	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, http.StatusCreated, map[int]string{
		id: "created",
	})
}

func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	var req GetOrdersRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{
			"error": "invalid get request",
		})
		return
	}

	order, ok := h.srv.GetOrder(req.ID)
	if !ok {
		jsonResponse(w, http.StatusNotFound, map[string]string{
			"error": "order not found",
		})
		return
	}

	jsonResponse(w, http.StatusOK, map[int]GetOrdersResponse{
		req.ID: {
			Status: order.Status,
			Dishes: order.Dishes,
		},
	})
}

func (h *OrderHandler) GetOrderList(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, h.srv.GetOrderList())
}
