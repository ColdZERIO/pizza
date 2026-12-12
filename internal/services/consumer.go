package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func (s *Services) consumerOverflow(ctx context.Context) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   s.writer.Topic,
		GroupID: "pizza-kitchen",
	})
	defer func() {
		if err := reader.Close(); err != nil {
			log.Printf("Close kafka reader: %v", err)
		}
	}()

	for ctx.Err() == nil {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("Read from kafka: %v", err)
			time.Sleep(time.Second)
			continue
		}

		if string(msg.Key) == s.runID {
			var event overflowJob
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("Skip invalid JSON at offset %d: %v", msg.Offset, err)
			} else if event.OrderID <= 0 || event.DurationMS <= 0 {
				log.Printf("Skip invalid job at offset %d", msg.Offset)
			} else {
				job := cookJob{
					orderID:  event.OrderID,
					duration: time.Duration(event.DurationMS) * time.Millisecond,
				}

				select {
				case s.jobs <- job:
					log.Printf("Order %d: Kafka -> jobs", job.orderID)
				case <-ctx.Done():
					return
				}
			}
		}

		if err := reader.CommitMessages(ctx, msg); err != nil && ctx.Err() == nil {
			log.Printf("Commit Kafka offset %d: %v", msg.Offset, err)
		}
	}
}
