package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/config"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/consumer"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/mailer"
)

func main() {
	log.Println("Starting Notification Service...")

	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: error loading .env file: %v", err)
		} else {
			log.Println("Loaded configuration from local .env file")
		}
	}

	cfg := config.LoadConfig()

	m := mailer.NewMailer(cfg.SMTP)
	c := consumer.NewKafkaConsumer(cfg.Kafka, m)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c.Start(ctx)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	log.Printf("Received signal: %v. Initiating shutdown...", sig)
	cancel()
	log.Println("Notification Service stopped gracefully.")
}
