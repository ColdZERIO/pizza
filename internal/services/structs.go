package services

import (
	"time"
)

type cookJob struct {
	orderID  int
	duration time.Duration
}

type overflowJob struct {
	OrderID    int   `json:"order_id"`
	DurationMS int64 `json:"duration_ms"`
}
