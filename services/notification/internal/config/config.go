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
	TLS                 bool
	SASLUsername        string
	SASLPassword        string
	SASLMechanism       string
	CACert              string
	CACertPath          string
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
			TLS:                 getKafkaTLSEnabled(),
			SASLUsername:        getEnv("KAFKA_SASL_USERNAME", ""),
			SASLPassword:        getEnv("KAFKA_SASL_PASSWORD", ""),
			SASLMechanism:       getEnv("KAFKA_SASL_MECHANISM", "SCRAM-SHA-256"),
			CACert:              getEnv("KAFKA_CA_CERT", ""),
			CACertPath:          getEnv("KAFKA_CA_CERT_PATH", ""),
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
	parts := strings.Split(valStr, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func getKafkaTLSEnabled() bool {
	if val, ok := os.LookupEnv("KAFKA_TLS"); ok && val != "" {
		b, err := strconv.ParseBool(val)
		if err == nil {
			return b
		}
	}
	return os.Getenv("KAFKA_SASL_USERNAME") != "" ||
		os.Getenv("KAFKA_CA_CERT") != "" ||
		os.Getenv("KAFKA_CA_CERT_PATH") != ""
}
