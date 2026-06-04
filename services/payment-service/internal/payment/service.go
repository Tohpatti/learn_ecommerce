package payment

import (
	"context"
	"fmt"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"

	"payment-service/internal/config"
	"payment-service/internal/messaging"
)

type Service struct {
	repo      *Repository
	midtrans  *MidtransClient
	publisher *messaging.Publisher
	cfg       *config.Config
}

func NewService(
	repo *Repository,
	cfg *config.Config,
	publisher *messaging.Publisher,
) *Service {
	return &Service{
		repo:      repo,
		midtrans:  NewMidtransClient(cfg.MidtransServerKey, cfg.MidtransEnv),
		publisher: publisher,
		cfg:       cfg,
	}
}

func toResponse(p *Payment) PaymentResponse {
	return PaymentResponse{
		ID:              p.ID,
		OrderID:         p.OrderID,
		UserID:          p.UserID,
		Amount:          p.Amount,
		Status:          p.Status,
		SnapToken:       p.SnapToken,
		SnapRedirectURL: p.SnapRedirectURL,
		CreatedAt:       p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:       p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (s *Service) CreatePayment(
	ctx context.Context,
	userID string,
	email string,
	req CreatePaymentRequest,
) (*PaymentResponse, error) {
	// 1. Cek apakah payment untuk order ini sudah ada
	existing, _ := s.repo.FindByOrderID(ctx, req.OrderID)
	if existing != nil {
		return nil, fmt.Errorf("payment for order %s already exists", req.OrderID)
	}

	// 2. Generate midtrans order ID
	midtransOrderID := fmt.Sprintf("ORDER-%s", req.OrderID)

	// 3. Simpan payment record dulu
	p, err := s.repo.Create(ctx, &Payment{
		OrderID:         req.OrderID,
		UserID:          userID,
		Amount:          req.Amount,
		MidtransOrderID: &midtransOrderID,
	})
	if err != nil {
		return nil, err
	}

	// 4. Build snap.Request menggunakan SDK struct
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  midtransOrderID,
			GrossAmt: int64(req.Amount), // Midtrans pakai integer (rupiah)
		},
		CustomerDetail: &midtrans.CustomerDetails{
			Email: email,
		},
	}

	// 5. Request Snap token ke Midtrans
	snapResp, err := s.midtrans.CreateSnapToken(snapReq)
	if err != nil {
		if deleteErr := s.repo.Delete(ctx, p.ID); deleteErr != nil {
			fmt.Printf("⚠️ Failed to delete payment record after Midtrans error: %v\n", deleteErr)
		}
		return nil, fmt.Errorf("failed to create Midtrans snap token: %w", err)
	}

	// 6. Update payment dengan snap token
	if err := s.repo.UpdateSnapToken(
		ctx, p.ID, snapResp.Token, snapResp.RedirectURL,
	); err != nil {
		if deleteErr := s.repo.Delete(ctx, p.ID); deleteErr != nil {
			fmt.Printf("⚠️ Failed to delete payment record after update error: %v\n", deleteErr)
		}
		return nil, err
	}

	p.SnapToken = &snapResp.Token
	p.SnapRedirectURL = &snapResp.RedirectURL

	resp := toResponse(p)
	return &resp, nil
}

func (s *Service) GetPaymentByOrderID(
	ctx context.Context,
	orderID string,
	userID string,
) (*PaymentResponse, error) {
	p, err := s.repo.FindByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("payment not found")
	}

	if p.UserID != userID {
		return nil, fmt.Errorf("payment not found")
	}

	resp := toResponse(p)
	return &resp, nil
}

func (s *Service) HandleWebhook(
	ctx context.Context,
	notification MidtransNotification,
) error {
	// 1. Verifikasi signature — pastikan dari Midtrans
	if !s.midtrans.VerifySignature(
		notification.OrderID,
		notification.StatusCode,
		notification.GrossAmount,
		notification.SignatureKey,
	) {
		return fmt.Errorf("invalid signature")
	}

	// 2. Cari payment berdasarkan midtrans order ID
	p, err := s.repo.FindByMidtransOrderID(ctx, notification.OrderID)
	if err != nil {
		return fmt.Errorf("payment not found for order: %s", notification.OrderID)
	}

	// 3. Tentukan status berdasarkan notification Midtrans
	var newStatus PaymentStatus
	switch notification.TransactionStatus {
	case "capture", "settlement":
		if notification.FraudStatus == "accept" || notification.FraudStatus == "" {
			newStatus = StatusPaid
		} else {
			newStatus = StatusFailed
		}
	case "deny", "cancel", "expire":
		newStatus = StatusFailed
	case "pending":
		newStatus = StatusPending
	default:
		return fmt.Errorf("unknown transaction status: %s", notification.TransactionStatus)
	}

	// 4. Skip kalau status tidak berubah
	if p.Status == newStatus {
		return nil
	}

	// 5. Update status di DB
	if err := s.repo.UpdateStatus(ctx, p.ID, newStatus); err != nil {
		return err
	}

	// 6. Publish event ke RabbitMQ kalau final status
	if newStatus == StatusPaid || newStatus == StatusFailed {
		event := PaymentCompletedEvent{
			OrderID: p.OrderID,
			Status:  newStatus,
		}

		if err := s.publisher.Publish(
			ctx,
			messaging.EventPaymentCompleted,
			event,
		); err != nil {
			fmt.Printf("⚠️ Failed to publish payment.completed: %v\n", err)
		}
	}

	return nil
}
