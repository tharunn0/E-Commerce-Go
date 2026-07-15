package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	SMTP  SMTPConfig
	Kafka KafkaConfig
}

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

type KafkaConfig struct {
	Brokers             []string
	OrderConfirmedTopic string
	OrderDeliveredTopic string
	OTPSentTopic        string
}

func LoadConfig() *Config {
	return &Config{
		SMTP: SMTPConfig{
			Host: getEnv("SMTP_HOST", "localhost"),
			Port: getEnvAsInt("SMTP_PORT", 1025),
			User: getEnv("SMTP_USER", ""),
			Pass: getEnv("SMTP_PASSWORD", ""),
			From: getEnv("SMTP_FROM", "no-reply@ecommerce.com"),
		},
		Kafka: KafkaConfig{
			Brokers:             getEnvAsSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
			OrderConfirmedTopic: getEnv("ORDER_CONFIRMED_TOPIC", "order-confirmed"),
			OrderDeliveredTopic: getEnv("ORDER_DELIVERED_TOPIC", "order-delivered"),
			OTPSentTopic:        getEnv("OTP_SENT_TOPIC", "otp-sent"),
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return i
}

func getEnvAsSlice(key string, fallback []string) []string {
	valStr := os.Getenv(key)
	if valStr == "" {
		return fallback
	}
	return strings.Split(valStr, ",")
}
