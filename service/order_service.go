package service

import "github.com/burakkuru5534/order-processing-system/domain"

// ======================
// STORE INTERFACE
// ======================

type OrderStore interface {
	Save(order domain.Order)
	GetAll() []domain.Order
}

// ======================
// SERVICE INTERFACE
// ======================

type OrderService interface {
	CreateOrder(order domain.Order)
	GetOrders() []domain.Order
}

// ======================
// IMPLEMENTATION
// ======================

type orderService struct {
	store OrderStore
}

// ======================
// CONSTRUCTOR (DI)
// ======================

func NewOrderService(store OrderStore) OrderService {
	return &orderService{
		store: store,
	}
}

// ======================
// BUSINESS LOGIC
// ======================

func (s *orderService) CreateOrder(order domain.Order) {
	if order.Quantity <= 0 {
		order.Quantity = 1
	}

	order.Status = domain.OrderPending

	s.store.Save(order)
}

// ======================
// READ OPERATIONS
// ======================

func (s *orderService) GetOrders() []domain.Order {
	return s.store.GetAll()
}
