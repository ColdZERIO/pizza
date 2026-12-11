package services

import (
	"log"
	"time"
)

func (s *Services) cooking(cookID int) {
	for job := range s.jobs {
		s.store.StartCooking(job.orderID, time.Now().Add(job.duration))
		log.Printf("Cook %d order %d: START", cookID, job.orderID)
		time.Sleep(job.duration)
		s.store.Done(job.orderID)
		log.Printf("Cook %d order %d:\t DONE", cookID, job.orderID)
	}
}
