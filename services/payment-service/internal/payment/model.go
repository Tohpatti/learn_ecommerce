package payment

import "time"

type PaymentStatus string

const (
	StatusPending PaymentStatus = "PENDING"
	StatusPaid    PaymentStatus = "PAID"
	StatusFailed  PaymentStatus = "FAILED"
	StatusExpired PaymentStatus = "EXPIRED"
)

type Payment struct {
	ID               string        `json:"id"`
	OrderID          string        `json:"order_id"`
	UserID           string        `json:"user_id"`
	Amount           float64       `json:"amount"`
	Status           PaymentStatus `json:"status"`
	SnapToken        *string       `json:"snap_token"`
	SnapRedirectURL  *string       `json:"snap_redirect_url"`
	MidtransOrderID  *string       `json:"midtrans_order_id"`
	PaidAt           *time.Time    `json:"paid_at"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}