package handler

import (
	"encoding/json"
	"net/http"

	"github.com/burakkuru5534/order-processing-system/domain"
	"github.com/burakkuru5534/order-processing-system/service"
	"github.com/burakkuru5534/order-processing-system/worker"
)

type OrderHandler struct {
	pool    *worker.WPool
	service service.OrderService
}

func NewOrderHandler(pool *worker.WPool, service service.OrderService) *OrderHandler {
	return &OrderHandler{
		pool:    pool,
		service: service,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {

	var order domain.Order

	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	// default status
	order.Status = domain.OrderPending

	// async submit
	h.pool.Submit(order)

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte("order received"))
}

func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {

	orders := h.service.GetOrders()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}
