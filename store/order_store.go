package store

import (
	"sync"

	"github.com/burakkuru5534/order-processing-system/domain"
)

type OrderStore struct {
	mutex  sync.RWMutex
	orders map[int]domain.Order
}

func NewOrderStore() *OrderStore {
	return &OrderStore{
		orders: make(map[int]domain.Order),
	}
}

func (s *OrderStore) Save(order domain.Order) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.orders[order.ID] = order
}

func (s *OrderStore) GetAll() []domain.Order {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	orders := make([]domain.Order, 0, len(s.orders))
	for _, order := range s.orders {
		orders = append(orders, order)
	}
	return orders
}
