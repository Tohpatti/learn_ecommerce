package order

import (
	"encoding/json"
	"net/http"

	"order-service/internal/middleware"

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

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized access attempt to create product")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Invalid request body",
			zap.Error(err),
			zap.String("userId", user.UserID))
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, err := h.service.CreateOrder(r.Context(), user.UserID, req)
	if err != nil {
		h.logger.Error("Failed to create order",
			zap.Error(err),
			zap.String("userId", user.UserID))
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("Order created",
		zap.String("orderID", order.ID),
		zap.String("userId", user.UserID),
	)
	h.writeJSON(w, http.StatusCreated, order)
}

func (h *Handler) GetMyOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized get my orders request")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	h.logger.Info("get my orders request", zap.String("userId", user.UserID))

	orders, err := h.service.GetMyOrders(r.Context(), user.UserID)
	if err != nil {
		h.logger.Error("Failed to fetch orders",
			zap.Error(err),
			zap.String("userId", user.UserID))
		h.writeError(w, http.StatusInternalServerError, "Failed to fetch orders")
		return
	}

	h.logger.Info("Orders fetched", zap.String("userId", user.UserID), zap.Int("orders_count", len(orders)))
	h.writeJSON(w, http.StatusOK, orders)
}

func (h *Handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized get order by id request")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	orderID := chi.URLParam(r, "id")
	h.logger.Info("get order by id request",
		zap.String("userId", user.UserID),
		zap.String("orderId", orderID))

	order, err := h.service.GetOrderByID(r.Context(), orderID, user.UserID)
	if err != nil {
		h.logger.Error("Order not found",
			zap.Error(err), zap.String("userId", user.UserID),
			zap.String("orderId", orderID))
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.logger.Info("Order retrieved",
		zap.String("userId", user.UserID),
		zap.String("orderId", orderID))
	h.writeJSON(w, http.StatusOK, order)
}

func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized cancel order request")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	orderID := chi.URLParam(r, "id")
	h.logger.Info("Handling cancel order request", zap.String("orderId", orderID))

	order, err := h.service.CancelOrder(r.Context(), orderID, user.UserID)
	if err != nil {
		h.logger.Error("Failed to cancel order",
			zap.Error(err), zap.String("userId", user.UserID),
			zap.String("orderId", orderID))
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("Order cancelled",
		zap.String("userId", user.UserID),
		zap.String("orderId", orderID))
	h.writeJSON(w, http.StatusOK, order)
}
