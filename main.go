package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"pizza/internal/handlers"
	"pizza/internal/services"
	"pizza/internal/storage"
	"syscall"
	"time"

	"github.com/go-chi/chi"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	menu := map[string]time.Duration{
		"pizza":      10 * time.Second,
		"burger":     8 * time.Second,
		"free":       4 * time.Second,
		"cheesecake": 6 * time.Second,
		"coffee":     3 * time.Second,
		"tea":        2 * time.Second,
	}

	store := storage.NewOrderStorage()
	srv := services.NewOrderServices(store, menu)
	handler := handlers.NewOrderHandler(srv)

	router := chi.NewRouter()
	router.Post("/order", handler.CreateOrder)
	router.Get("/get", handler.GetOrders)
	router.Get("/list", handler.GetOrderList)

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	httpServer := &http.Server{
		Addr:        ":8080",
		Handler:     router,
		ReadTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Starting HTTP server on %s", httpServer.Addr)
		serverErr <- httpServer.ListenAndServe()
	}()

	var cause error

	select {
	case <-signalCtx.Done():
	case cause = <-serverErr:
	}

	stop()

	httpErr := httpServer.Shutdown(context.Background())
	srv.Close()
	return errors.Join(cause, httpErr)
}
