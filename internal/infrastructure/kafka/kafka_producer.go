package kafka

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"
	"github.com/tharunn0/E-Commerce-Go/internal/config"
	"go.uber.org/zap"
)

type OrderItemEvent struct {
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	TotalPrice  float64 `json:"total_price"`
}

type OrderEvent struct {
	OrderID      string           `json:"order_id"`
	UserID       int64            `json:"user_id"`
	Email        string           `json:"email"`
	CustomerName string           `json:"customer_name"`
	Subtotal     float64          `json:"subtotal"`
	ShippingCost float64          `json:"shipping_cost"`
	TaxAmount    float64          `json:"tax_amount"`
	TotalAmount  float64          `json:"total_amount"`
	Items        []OrderItemEvent `json:"items"`
}

type OTPEvent struct {
	Email           string `json:"email"`
	OTP             string `json:"otp"`
	ExpiryInMinutes int    `json:"expiry_in_minutes"`
}

type KafkaProducer struct {
	brokers   []string
	logger    *zap.Logger
	writers   map[string]*kafka.Writer
	transport *kafka.Transport
}

func buildTransport(cfg config.KafkaSettings) (*kafka.Transport, error) {
	if !cfg.TLS && cfg.SASLUsername == "" {
		return nil, nil
	}

	transport := &kafka.Transport{}

	if cfg.TLS {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if pool, err := loadCACertPool(cfg.CACert, cfg.CACertPath); err != nil {
			return nil, err
		} else if pool != nil {
			tlsCfg.RootCAs = pool
		}
		transport.TLS = tlsCfg
	}

	if cfg.SASLUsername != "" {
		mech, err := buildSASLMechanism(cfg.SASLMechanism, cfg.SASLUsername, cfg.SASLPassword)
		if err != nil {
			return nil, err
		}
		transport.SASL = mech
	}

	return transport, nil
}

func buildSASLMechanism(mechanism, username, password string) (sasl.Mechanism, error) {
	switch strings.ToUpper(strings.TrimSpace(mechanism)) {
	case "", "SCRAM-SHA-256":
		return scram.Mechanism(scram.SHA256, username, password)
	case "SCRAM-SHA-512":
		return scram.Mechanism(scram.SHA512, username, password)
	case "PLAIN":
		return plain.Mechanism{Username: username, Password: password}, nil
	default:
		return nil, fmt.Errorf("unsupported KAFKA_SASL_MECHANISM: %s", mechanism)
	}
}

func loadCACertPool(caCert, caCertPath string) (*x509.CertPool, error) {
	var pemBytes []byte
	switch {
	case caCertPath != "":
		b, err := os.ReadFile(caCertPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read KAFKA_CA_CERT_PATH: %w", err)
		}
		pemBytes = b
	case caCert != "":
		normalized := strings.ReplaceAll(strings.TrimSpace(caCert), `\n`, "\n")
		if strings.Contains(normalized, "BEGIN CERTIFICATE") {
			pemBytes = []byte(normalized)
		} else {
			decoded, err := base64.StdEncoding.DecodeString(normalized)
			if err != nil {
				return nil, fmt.Errorf("KAFKA_CA_CERT must be PEM or base64-encoded PEM: %w", err)
			}
			pemBytes = decoded
		}
	default:
		return nil, nil
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemBytes) {
		return nil, fmt.Errorf("failed to parse Kafka CA certificate PEM")
	}
	return pool, nil
}

func NewKafkaProducer(cfg config.KafkaSettings, logger *zap.Logger) *KafkaProducer {
	transport, err := buildTransport(cfg)
	if err != nil {
		logger.Fatal("Failed to configure Kafka TLS/SASL transport", zap.Error(err))
	}

	writers := make(map[string]*kafka.Writer)
	for _, topic := range []string{"order-confirmed", "order-delivered", "otp-sent"} {
		w := &kafka.Writer{
			Addr:                   kafka.TCP(cfg.Brokers...),
			Topic:                  topic,
			Balancer:               &kafka.LeastBytes{},
			AllowAutoTopicCreation: true,
		}
		if transport != nil {
			w.Transport = transport
		}
		writers[topic] = w
	}

	return &KafkaProducer{
		brokers:   cfg.Brokers,
		logger:    logger,
		writers:   writers,
		transport: transport,
	}
}

func (p *KafkaProducer) PublishOrderConfirmed(ctx context.Context, event OrderEvent) error {
	return p.publish(ctx, "order-confirmed", event.OrderID, event)
}

func (p *KafkaProducer) PublishOrderDelivered(ctx context.Context, event OrderEvent) error {
	return p.publish(ctx, "order-delivered", event.OrderID, event)
}

func (p *KafkaProducer) PublishOTPSent(ctx context.Context, event OTPEvent) error {
	return p.publish(ctx, "otp-sent", event.Email, event)
}

func (p *KafkaProducer) publish(ctx context.Context, topic string, key string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		p.logger.Error("Failed to marshal kafka payload", zap.String("topic", topic), zap.Error(err))
		return err
	}

	w, ok := p.writers[topic]
	if !ok {
		w = &kafka.Writer{
			Addr:     kafka.TCP(p.brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		}
		if p.transport != nil {
			w.Transport = p.transport
		}
		p.writers[topic] = w
	}

	err = w.WriteMessages(ctx, kafka.Message{
		Key:   []byte(key),
		Value: data,
	})
	if err != nil {
		p.logger.Error("Failed to write message to kafka", zap.String("topic", topic), zap.Error(err))
		return err
	}

	p.logger.Info("Successfully published event to Kafka", zap.String("topic", topic), zap.String("key", key))
	return nil
}

func (p *KafkaProducer) Close() error {
	for _, w := range p.writers {
		if err := w.Close(); err != nil {
			p.logger.Error("Error closing kafka writer", zap.Error(err))
		}
	}
	return nil
}
