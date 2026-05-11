package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notification-service/internal/subscriber"

	"github.com/nats-io/nats.go"
)

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	var nc *nats.Conn
	var err error
	delays := []time.Duration{1, 2, 4, 8, 16}
	for i, d := range delays {
		nc, err = nats.Connect(natsURL)
		if err == nil {
			break
		}
		log.Printf("attempt %d: cannot connect to NATS: %v — retrying in %ds", i+1, err, d)
		time.Sleep(d * time.Second)
	}
	if err != nil {
		log.Fatalf("failed to connect to NATS after retries: %v", err)
	}
	defer nc.Drain()
	log.Printf("notification-service connected to NATS at %s", natsURL)

	subscriber.Subscribe(nc)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	log.Println("shutting down notification-service...")
}
