package payment

// Request
type CreatePaymentRequest struct {
	OrderID string  `json:"orderId"`
	Amount  float64 `json:"amount"`
}

// Response
type PaymentResponse struct {
	ID              string        `json:"id"`
	OrderID         string        `json:"orderId"`
	UserID          string        `json:"userId"`
	Amount          float64       `json:"amount"`
	Status          PaymentStatus `json:"status"`
	SnapToken       *string       `json:"snapToken"`
	SnapRedirectURL *string       `json:"snapRedirectUrl"`
	CreatedAt       string        `json:"createdAt"`
	UpdatedAt       string        `json:"updatedAt"`
}

// Midtrans Snap response
type SnapResponse struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// Midtrans webhook notification
type MidtransNotification struct {
	OrderID           string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
	StatusCode        string `json:"status_code"`
}

// Event payload untuk RabbitMQ
type PaymentCompletedEvent struct {
	OrderID string        `json:"orderId"`
	Status  PaymentStatus `json:"status"`
}
