package storage

import "time"

type OrderDescriptions struct {
	ID          int
	Dishes      []string
	CookingTime time.Duration
	WillDoneAt  time.Time
	Status      string
}

var OrderBase = make(map[int]OrderDescriptions) // order_id : order
