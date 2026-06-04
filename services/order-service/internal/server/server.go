package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	"order-service/internal/config"
	"order-service/internal/messaging"
	"order-service/internal/middleware"
	"order-service/internal/order"
)

type Server struct {
	cfg     *config.Config
	db      *pgxpool.Pool
	rmqConn *amqp.Connection
	logger  *zap.Logger
	router  *chi.Mux
}

func New(
	cfg *config.Config,
	db *pgxpool.Pool,
	rmqConn *amqp.Connection,
	logger *zap.Logger,
) *Server {
	s := &Server{
		cfg:     cfg,
		db:      db,
		rmqConn: rmqConn,
		logger:  logger,
		router:  chi.NewRouter(),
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
	// Health check
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Setup dependencies
	publisher, err := messaging.NewPublisher(s.cfg.RabbitMQURL)
	if err != nil {
		panic(fmt.Sprintf("failed to create publisher: %v", err))
	}

	orderRepo := order.NewRepository(s.db)
	orderService := order.NewService(orderRepo, publisher, s.cfg)
	orderHandler := order.NewHandler(orderService, s.logger)

	s.router.Group(func(r chi.Router) {
		r.Use(middleware.Auth(s.cfg))
		r.Post("/orders", orderHandler.CreateOrder)
		r.Get("/orders/me", orderHandler.GetMyOrders)
		r.Get("/orders/{id}", orderHandler.GetOrderByID)
		r.Put("/orders/{id}/cancel", orderHandler.CancelOrder)
	})
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.cfg.Port)
	fmt.Printf("🚀 Order service running on port %s\n", s.cfg.Port)
	return http.ListenAndServe(addr, s.router)
}
