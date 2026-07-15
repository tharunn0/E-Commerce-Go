package consumer

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrderEvent_Parsing(t *testing.T) {
	jsonData := `{
		"order_id": "ORD-7788",
		"user_id": 1002,
		"email": "customer@example.com",
		"customer_name": "John Doe",
		"subtotal": 1350.50,
		"shipping_cost": 150.00,
		"tax_amount": 0.00,
		"total_amount": 1500.50,
		"items": [
			{
				"product_name": "Premium Keyboard",
				"quantity": 1,
				"unit_price": 1350.50,
				"total_price": 1350.50
			}
		]
	}`

	var event OrderEvent
	err := json.Unmarshal([]byte(jsonData), &event)
	
	assert.NoError(t, err)
	assert.Equal(t, "ORD-7788", event.OrderID)
	assert.Equal(t, int64(1002), event.UserID)
	assert.Equal(t, "customer@example.com", event.Email)
	assert.Equal(t, "John Doe", event.CustomerName)
	assert.Equal(t, 1350.50, event.Subtotal)
	assert.Equal(t, 150.00, event.ShippingCost)
	assert.Equal(t, 0.00, event.TaxAmount)
	assert.Equal(t, 1500.50, event.TotalAmount)
	assert.Len(t, event.Items, 1)
	assert.Equal(t, "Premium Keyboard", event.Items[0].ProductName)
	assert.Equal(t, 1, event.Items[0].Quantity)
	assert.Equal(t, 1350.50, event.Items[0].UnitPrice)
	assert.Equal(t, 1350.50, event.Items[0].TotalPrice)
}

func TestOTPEvent_Parsing(t *testing.T) {
	jsonData := `{
		"email": "user@example.com",
		"otp": "123456",
		"expiry_in_minutes": 5
	}`

	var event OTPEvent
	err := json.Unmarshal([]byte(jsonData), &event)

	assert.NoError(t, err)
	assert.Equal(t, "user@example.com", event.Email)
	assert.Equal(t, "123456", event.OTP)
	assert.Equal(t, 5, event.ExpiryInMinutes)
}
