package db

import (
	"context"
	"fmt"
	"os"
	"time"
)

// Database interface — all adapters implement this.
type Database interface {
	Connect(ctx context.Context) error
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
	Health() string
}

// ConnectWithRetry connects to the database with exponential backoff.
func ConnectWithRetry(db Database, maxRetries int) error {
	ctx := context.Background()
	delays := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 800 * time.Millisecond, 1600 * time.Millisecond}

	for i := 0; i <= maxRetries; i++ {
		if err := db.Connect(ctx); err != nil {
			if i == maxRetries {
				return fmt.Errorf("failed to connect after %d retries: %w", maxRetries, err)
			}
			delay := delays[i]
			if i >= len(delays) {
				delay = delays[len(delays)-1]
			}
			time.Sleep(delay)
			continue
		}
		return nil
	}
	return nil
}

// GetDatabaseURL reads DATABASE_URL from environment.
func GetDatabaseURL() string {
	return os.Getenv("DATABASE_URL")
}
