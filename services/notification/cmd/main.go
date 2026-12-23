package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/config"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/consumer"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/logger"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/mailer"
	"go.uber.org/zap"
)

func main() {
	log := logger.InitLogger()
	defer log.Sync()

	log.Info("Starting Notification Service...")

	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(); err != nil {
			log.Warn("Error loading .env file", zap.Error(err))
		} else {
			log.Info("Loaded configuration from local .env file")
		}
	}

	cfg := config.LoadConfig()

	m := mailer.NewMailer(cfg.SMTP, log)
	c := consumer.NewKafkaConsumer(cfg.Kafka, m, log)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	c.Start(ctx)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	log.Info("Received signal, initiating shutdown...", zap.String("signal", sig.String()))
	cancel()
	log.Info("Notification Service stopped gracefully.")
}
