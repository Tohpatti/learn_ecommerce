package server

import (
	"fmt"
	"net/http"

	"product-service/internal/config"
	"product-service/internal/middleware"
	"product-service/internal/product"
	"product-service/internal/storage"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

type Server struct {
	cfg      *config.Config
	db       *pgxpool.Pool
	rmqConn  *amqp.Connection
	s3Client *s3.Client
	logger   *zap.Logger
	router   *chi.Mux
}

func New(cfg *config.Config, db *pgxpool.Pool, rmqConn *amqp.Connection,
	s3Client *s3.Client, logger *zap.Logger) *Server {
	s := &Server{
		cfg:      cfg,
		db:       db,
		rmqConn:  rmqConn,
		s3Client: s3Client,
		logger:   logger,
		router:   chi.NewRouter(),
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	s.router.Use(chiMiddleware.Logger)    // log setiap request
	s.router.Use(chiMiddleware.Recoverer) // recover dari panic
}

func (s *Server) setupRoutes() {
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	uploader := storage.NewS3Uploader(s.s3Client, s.cfg.AWSS3Bucket, s.cfg.AWSRegion)

	productRepo := product.NewRepository(s.db)
	productService := product.NewService(productRepo, uploader)
	productHandler := product.NewHandler(productService, s.logger)

	s.router.Get("/products", productHandler.GetAll)
	s.router.Get("/products/{id}", productHandler.GetByID)

	s.router.Group(func(r chi.Router) {
		r.Use(middleware.Auth(s.cfg))
		r.Use(middleware.Authorize("ADMIN"))
		r.Post("/products", productHandler.Create)
		r.Put("/products/{id}", productHandler.Update)
		r.Delete("/products/{id}", productHandler.Delete)
		r.Post("/products/{id}/image", productHandler.UploadImage)
	})
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%s", s.cfg.Port)
	fmt.Printf("🚀 Product service running on port %s\n", s.cfg.Port)
	return http.ListenAndServe(addr, s.router)
}
