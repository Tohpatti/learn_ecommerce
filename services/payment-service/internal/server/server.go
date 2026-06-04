package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	"payment-service/internal/config"
	"payment-service/internal/messaging"
	"payment-service/internal/middleware"
	"payment-service/internal/payment"
)

type Server struct {
	cfg    *config.Config
	db     *pgxpool.Pool
	rmq    *amqp.Connection
	logger *zap.Logger
	router *chi.Mux
}

func New(cfg *config.Config, db *pgxpool.Pool, rmq *amqp.Connection, logger *zap.Logger) *Server {
	s := &Server{
		cfg:    cfg,
		db:     db,
		rmq:    rmq,
		logger: logger,
		router: chi.NewRouter(),
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	s.router.Use(chiMiddleware.Logger)
	s.router.Use(chiMiddleware.Recoverer)
}

func (s *Server) setupRoutes() {
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Setup dependencies
	publisher, err := messaging.NewPublisher(s.cfg.RabbitMQURL)
	if err != nil {
		panic(fmt.Sprintf("failed to create publisher: %v", err))
	}

	paymentRepo := payment.NewRepository(s.db)
	paymentService := payment.NewService(paymentRepo, s.cfg, publisher)
	paymentHandler := payment.NewHandler(paymentService, s.logger)

	// Webhook — public, Midtrans yang call ini
	s.router.Post("/payments/webhook", paymentHandler.HandleWebhook)

	// Protected routes
	s.router.Group(func(r chi.Router) {
		r.Use(middleware.Auth(s.cfg))
		r.Post("/payments", paymentHandler.CreatePayment)
		r.Get("/payments/{orderId}", paymentHandler.GetPaymentByOrderID)
	})
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.cfg.Port)
	fmt.Printf("🚀 Payment service running on port %s\n", s.cfg.Port)
	return http.ListenAndServe(addr, s.router)
}
