package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.Printf("worker-notifications worker starting...")

	// TODO: Connect to Redis Stream and consume messages
	// stream := os.Getenv("REDIS_STREAM")
	// group := "worker-notifications-group"

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sigChan:
			log.Println("Shutting down worker-notifications worker...")
			return
		case <-ticker.C:
			log.Println("worker-notifications: heartbeat")
			process()
		}
	}
}

func process() {
	// TODO: implement your worker logic
	_ = os.Getenv("REDIS_URL")
}
