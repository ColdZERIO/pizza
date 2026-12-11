package storage

import (
	"sync"
	"time"
)

type OrderStorage interface {
	Create(id int, dishes []string, duration time.Duration)
	Get(id int) (OrderDescriptions, bool)
	GetOrderList() []OrderDescriptions
	StartCooking(id int, willDoneAt time.Time)
	Done(id int)
}

type Storage struct {
	orders map[int]OrderDescriptions
	mu     sync.RWMutex
}

func NewOrderStorage() *Storage {
	return &Storage{orders: make(map[int]OrderDescriptions)}
}

func (s *Storage) Create(id int, dishes []string, duration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.orders[id] = OrderDescriptions{
		ID:          id,
		Dishes:      dishes,
		CookingTime: duration,
		Status:      "created",
	}
}

func (s *Storage) StartCooking(id int, willDoneAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := s.orders[id]
	order.Status = "cooking"
	order.WillDoneAt = willDoneAt
	s.orders[id] = order
}

func (s *Storage) Done(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := s.orders[id]
	order.Status = "done"
	s.orders[id] = order
}

func (s *Storage) Get(id int) (OrderDescriptions, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, ok := s.orders[id]
	return order, ok
}

func (s *Storage) GetOrderList() []OrderDescriptions {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orders := make([]OrderDescriptions, 0, len(s.orders))
	for _, order := range s.orders {
		orders = append(orders, order)
	}
	return orders
}
