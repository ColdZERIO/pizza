package services

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"pizza/internal/storage"
)

const (
	cookerCount = 5
	queueSize   = 20
)

type OrderService interface {
	Create(dishes []string) (int, error)
	GetOrder(id int) (storage.OrderDescriptions, bool)
	GetOrderList() []storage.OrderDescriptions
}

type cookJob struct {
	orderID  int
	duration time.Duration
}

type Services struct {
	store   storage.OrderStorage
	menu    map[string]time.Duration
	jobs    chan cookJob
	wg      sync.WaitGroup
	orderID atomic.Int64
}

func NewOrderServices(store storage.OrderStorage, menu map[string]time.Duration) *Services {
	s := &Services{
		store: store,
		menu:  menu,
		jobs:  make(chan cookJob, queueSize),
	}

	for i := range cookerCount {
		s.wg.Go(func() {
			s.cooking(i + 1)
		})
	}

	return s
}

func (s *Services) Create(dishes []string) (int, error) {
	if len(dishes) == 0 {
		return 0, fmt.Errorf("invalid order: order is empty")
	}

	var totalDuration time.Duration
	for _, dish := range dishes {
		duration, ok := s.menu[dish]
		if !ok {
			return 0, fmt.Errorf("invalid dish: %s", dish)
		}
		totalDuration += duration
	}

	id := int(s.orderID.Add(1))
	s.store.Create(id, dishes, totalDuration)
	s.jobs <- cookJob{orderID: id, duration: totalDuration}

	return id, nil
}

func (s *Services) GetOrder(id int) (storage.OrderDescriptions, bool) {
	return s.store.Get(id)
}

func (s *Services) GetOrderList() []storage.OrderDescriptions {
	return s.store.GetOrderList()
}

func (s *Services) Close() {
	close(s.jobs)
	s.wg.Wait()
}
