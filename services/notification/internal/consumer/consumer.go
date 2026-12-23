package consumer

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/config"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/mailer"
	"go.uber.org/zap"
)

type OrderItem struct {
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	TotalPrice  float64 `json:"total_price"`
}

type OrderEvent struct {
	OrderID      string      `json:"order_id"`
	UserID       int64       `json:"user_id"`
	Email        string      `json:"email"`
	CustomerName string      `json:"customer_name"`
	Subtotal     float64     `json:"subtotal"`
	ShippingCost float64     `json:"shipping_cost"`
	TaxAmount    float64     `json:"tax_amount"`
	TotalAmount  float64     `json:"total_amount"`
	Items        []OrderItem `json:"items"`
}

type OTPEvent struct {
	Email           string `json:"email"`
	OTP             string `json:"otp"`
	ExpiryInMinutes int    `json:"expiry_in_minutes"`
}

type KafkaConsumer struct {
	brokers []string
	mailer  *mailer.Mailer
	readers []*kafka.Reader
	logger  *zap.Logger
}

func buildDialer(cfg config.KafkaConfig) (*kafka.Dialer, error) {
	if !cfg.TLS && cfg.SASLUsername == "" {
		return nil, nil
	}

	dialer := &kafka.Dialer{
		Timeout:   10 * time.Second,
		DualStack: true,
	}

	if cfg.TLS {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if pool, err := loadCACertPool(cfg.CACert, cfg.CACertPath); err != nil {
			return nil, err
		} else if pool != nil {
			tlsCfg.RootCAs = pool
		}
		dialer.TLS = tlsCfg
	}

	if cfg.SASLUsername != "" {
		mech, err := buildSASLMechanism(cfg.SASLMechanism, cfg.SASLUsername, cfg.SASLPassword)
		if err != nil {
			return nil, err
		}
		dialer.SASLMechanism = mech
	}

	return dialer, nil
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

func NewKafkaConsumer(cfg config.KafkaConfig, m *mailer.Mailer, logger *zap.Logger) *KafkaConsumer {
	dialer, err := buildDialer(cfg)
	if err != nil {
		logger.Fatal("Failed to configure Kafka TLS/SASL dialer", zap.Error(err))
	}

	rConfirmed := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.OrderConfirmedTopic,
		GroupID:  "notification-service-group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
		Dialer:   dialer,
	})

	rDelivered := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.OrderDeliveredTopic,
		GroupID:  "notification-service-group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
		Dialer:   dialer,
	})

	rOTP := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.OTPSentTopic,
		GroupID:  "notification-service-group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
		Dialer:   dialer,
	})

	return &KafkaConsumer{
		brokers: cfg.Brokers,
		mailer:  m,
		readers: []*kafka.Reader{rConfirmed, rDelivered, rOTP},
		logger:  logger,
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	for _, reader := range c.readers {
		go c.consumeLoop(ctx, reader)
	}
}

func (c *KafkaConsumer) consumeLoop(ctx context.Context, r *kafka.Reader) {
	defer r.Close()
	topic := r.Config().Topic
	c.logger.Info("Starting consumer loop", zap.String("topic", topic))

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			select {
			case <-ctx.Done():
				c.logger.Info("Consumer context cancelled, stopping consumer loop", zap.String("topic", topic))
				return
			default:
				c.logger.Error("Error reading message from Kafka", zap.String("topic", topic), zap.Error(err))
				time.Sleep(1 * time.Second)
				continue
			}
		}

		c.logger.Info("Received Kafka message", zap.String("topic", msg.Topic), zap.String("key", string(msg.Key)))

		var emailErr error
		switch msg.Topic {
		case "order-confirmed":
			var event OrderEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				c.logger.Error("Error unmarshaling OrderEvent", zap.String("topic", msg.Topic), zap.Error(err))
				continue
			}
			subject := fmt.Sprintf("Your order %s has been confirmed!", event.OrderID)
			emailErr = c.mailer.SendOrderEmail(event.Email, subject, "order_confirmed.html", event)
			if emailErr != nil {
				c.logger.Error("Failed to send order confirmed email",
					zap.String("order_id", event.OrderID),
					zap.String("email", event.Email),
					zap.Error(emailErr),
				)
			} else {
				c.logger.Info("Processed order confirmed email",
					zap.String("order_id", event.OrderID),
					zap.String("email", event.Email),
				)
			}

		case "order-delivered":
			var event OrderEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				c.logger.Error("Error unmarshaling OrderEvent", zap.String("topic", msg.Topic), zap.Error(err))
				continue
			}
			subject := fmt.Sprintf("Your order %s has been delivered!", event.OrderID)
			emailErr = c.mailer.SendOrderEmail(event.Email, subject, "order_delivered.html", event)
			if emailErr != nil {
				c.logger.Error("Failed to send order delivered email",
					zap.String("order_id", event.OrderID),
					zap.String("email", event.Email),
					zap.Error(emailErr),
				)
			} else {
				c.logger.Info("Processed order delivered email",
					zap.String("order_id", event.OrderID),
					zap.String("email", event.Email),
				)
			}

		case "otp-sent":
			var event OTPEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				c.logger.Error("Error unmarshaling OTPEvent", zap.String("topic", msg.Topic), zap.Error(err))
				continue
			}
			emailData := struct {
				OTP             string
				ExpiryInMinutes int
				Year            string
			}{
				OTP:             event.OTP,
				ExpiryInMinutes: event.ExpiryInMinutes,
				Year:            fmt.Sprintf("%d", time.Now().Year()),
			}
			subject := "GadgetGrid — Verify Your Email"
			emailErr = c.mailer.SendOrderEmail(event.Email, subject, "email_verification.html", emailData)
			if emailErr != nil {
				c.logger.Error("Failed to send verification email",
					zap.String("email", event.Email),
					zap.Error(emailErr),
				)
			} else {
				c.logger.Info("Processed verification email",
					zap.String("email", event.Email),
				)
			}

		default:
			c.logger.Warn("Unknown Kafka topic", zap.String("topic", msg.Topic))
		}
	}
}
