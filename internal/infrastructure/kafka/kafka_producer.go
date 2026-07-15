package kafka

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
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
	brokers []string
	logger  *zap.Logger
	writers map[string]*kafka.Writer
}

func NewKafkaProducer(brokers []string, logger *zap.Logger) *KafkaProducer {
	writers := make(map[string]*kafka.Writer)

	for _, topic := range []string{"order-confirmed", "order-delivered", "otp-sent"} {
		writers[topic] = &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  topic,
			Balancer:               &kafka.LeastBytes{},
			AllowAutoTopicCreation: true,
		}
	}

	return &KafkaProducer{
		brokers: brokers,
		logger:  logger,
		writers: writers,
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
