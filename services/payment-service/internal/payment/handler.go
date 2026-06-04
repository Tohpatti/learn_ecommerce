package payment

import (
	"encoding/json"
	"net/http"

	"payment-service/internal/middleware"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type Handler struct {
	service *Service
	logger  *zap.Logger
}

func NewHandler(service *Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"message": message})
}

func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized attempt to create payment")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreatePaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Invalid create payment request body", zap.Error(err))
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.OrderID == "" || req.Amount <= 0 {
		h.logger.Warn("Invalid create payment request: missing orderId or invalid amount",
			zap.String("orderId", req.OrderID),
			zap.Float64("amount", req.Amount))
		h.writeError(w, http.StatusBadRequest, "orderId and amount are required")
		return
	}

	payment, err := h.service.CreatePayment(
		r.Context(),
		user.UserID,
		user.Email,
		req,
	)

	if err != nil {
		h.logger.Warn("Failed to create payment",
			zap.Error(err),
			zap.String("userId", user.UserID),
		)
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("Payment created successfully",
		zap.String("paymentId", payment.ID),
		zap.String("orderId", payment.OrderID),
		zap.String("userId", payment.UserID),
		zap.String("status", string(payment.Status)))
	h.writeJSON(w, http.StatusCreated, payment)
}

func (h *Handler) GetPaymentByOrderID(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized attempt to retrieve payment by order ID")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	orderID := chi.URLParam(r, "orderId")

	payment, err := h.service.GetPaymentByOrderID(r.Context(), orderID, user.UserID)
	if err != nil {
		h.logger.Error("Failed to retrieve payment by order ID",
			zap.Error(err),
			zap.String("userId", user.UserID),
			zap.String("orderId", orderID))
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.logger.Info("Payment retrieved successfully",
		zap.String("paymentId", payment.ID),
		zap.String("orderId", payment.OrderID),
		zap.String("userId", payment.UserID),
		zap.String("status", string(payment.Status)))
	h.writeJSON(w, http.StatusOK, payment)
}

func (h *Handler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	var notification MidtransNotification
	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		h.logger.Warn("Invalid webhook notification body", zap.Error(err))
		h.writeError(w, http.StatusBadRequest, "Invalid notification body")
		return
	}

	if err := h.service.HandleWebhook(r.Context(), notification); err != nil {
		h.logger.Error("Failed to handle webhook",
			zap.Error(err),
			zap.String("orderId", notification.OrderID))
		h.writeJSON(w, http.StatusOK, map[string]string{"message": "OK"})
		return
	}

	h.logger.Info("Webhook handled successfully",
		zap.String("orderId", notification.OrderID),
		zap.String("transactionStatus", notification.TransactionStatus))
	h.writeJSON(w, http.StatusOK, map[string]string{"message": "OK"})
}
