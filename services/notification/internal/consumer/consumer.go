package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/config"
	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/mailer"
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
}

func NewKafkaConsumer(cfg config.KafkaConfig, m *mailer.Mailer) *KafkaConsumer {
	rConfirmed := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.OrderConfirmedTopic,
		GroupID:  "notification-service-group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	rDelivered := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.OrderDeliveredTopic,
		GroupID:  "notification-service-group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	rOTP := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		Topic:    cfg.OTPSentTopic,
		GroupID:  "notification-service-group",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	return &KafkaConsumer{
		brokers: cfg.Brokers,
		mailer:  m,
		readers: []*kafka.Reader{rConfirmed, rDelivered, rOTP},
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	for _, reader := range c.readers {
		go c.consumeLoop(ctx, reader)
	}
}

func (c *KafkaConsumer) consumeLoop(ctx context.Context, r *kafka.Reader) {
	defer r.Close()
	log.Printf("Starting consumer loop for topic: %s", r.Config().Topic)

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			select {
			case <-ctx.Done():
				log.Printf("Consumer context cancelled, stopping consumer loop for topic: %s", r.Config().Topic)
				return
			default:
				log.Printf("Error reading message from topic %s: %v", r.Config().Topic, err)
				time.Sleep(1 * time.Second)
				continue
			}
		}

		log.Printf("Received message from topic %s, key: %s", msg.Topic, string(msg.Key))

		var emailErr error
		switch msg.Topic {
		case "order-confirmed":
			var event OrderEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("Error unmarshaling OrderEvent: %v", err)
				continue
			}
			subject := fmt.Sprintf("Your order %s has been confirmed!", event.OrderID)
			emailErr = c.mailer.SendOrderEmail(event.Email, subject, "order_confirmed.html", event)
			if emailErr != nil {
				log.Printf("Failed to send email for order %s: %v", event.OrderID, emailErr)
			} else {
				log.Printf("Successfully sent email for order %s to %s", event.OrderID, event.Email)
			}

		case "order-delivered":
			var event OrderEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("Error unmarshaling OrderEvent: %v", err)
				continue
			}
			subject := fmt.Sprintf("Your order %s has been delivered!", event.OrderID)
			emailErr = c.mailer.SendOrderEmail(event.Email, subject, "order_delivered.html", event)
			if emailErr != nil {
				log.Printf("Failed to send email for order %s: %v", event.OrderID, emailErr)
			} else {
				log.Printf("Successfully sent email for order %s to %s", event.OrderID, event.Email)
			}

		case "otp-sent":
			var event OTPEvent
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				log.Printf("Error unmarshaling OTPEvent: %v", err)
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
				log.Printf("Failed to send verification email: %v", emailErr)
			} else {
				log.Printf("Successfully sent verification email to %s", event.Email)
			}

		default:
			log.Printf("Unknown topic: %s", msg.Topic)
		}
	}
}
