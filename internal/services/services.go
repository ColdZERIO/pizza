package services

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"pizza/internal/storage"

	"github.com/segmentio/kafka-go"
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

type Services struct {
	store        storage.OrderStorage
	runID        string
	menu         map[string]time.Duration
	jobs         chan cookJob
	wg           sync.WaitGroup
	consumerWG   sync.WaitGroup
	stopConsumer context.CancelFunc
	orderID      atomic.Int64
	writer       *kafka.Writer
}

func NewOrderServices(store storage.OrderStorage, menu map[string]time.Duration) *Services {
	ctx, cancel := context.WithCancel(context.Background())

	s := &Services{
		runID:        rand.Text(),
		stopConsumer: cancel,
		store:        store,
		menu:         menu,
		jobs:         make(chan cookJob, queueSize),
		writer: &kafka.Writer{
			Addr:         kafka.TCP("localhost:9092"),
			Topic:        "orders-overflow",
			RequiredAcks: kafka.RequireOne,
			BatchSize:    1,
		},
	}

	for i := range cookerCount {
		s.wg.Go(func() {
			s.cooking(i + 1)
		})
	}

	s.consumerWG.Go(func() {
		s.consumerOverflow(ctx)
	})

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

	job := cookJob{
		orderID:  id,
		duration: totalDuration,
	}

	select {
	case s.jobs <- job:
		return id, nil
	default:
		payload, err := json.Marshal(overflowJob{
			OrderID:    job.orderID,
			DurationMS: job.duration.Milliseconds(),
		})
		if err != nil {
			return id, fmt.Errorf("encode order %d: %w", id, err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err = s.writer.WriteMessages(ctx, kafka.Message{
			Key:   []byte(s.runID),
			Value: payload,
		}); err != nil {
			return id, fmt.Errorf("publish order %d: %w", id, err)
		}

		log.Printf("Order %d send to kafka", id)
		return id, nil
	}
}

func (s *Services) GetOrder(id int) (storage.OrderDescriptions, bool) {
	return s.store.Get(id)
}

func (s *Services) GetOrderList() []storage.OrderDescriptions {
	return s.store.GetOrderList()
}

func (s *Services) Close() {
	s.stopConsumer()
	s.consumerWG.Wait()
	close(s.jobs)
	s.wg.Wait()

	if err := s.writer.Close(); err != nil {
		log.Printf("Close kafka writer: %v", err)
	}
}
