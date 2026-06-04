package product

import (
	"encoding/json"
	"net/http"

	"product-service/internal/middleware"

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

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Fetching all products")

	products, err := h.service.GetAll(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch products", zap.Error(err))
		h.writeError(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	h.logger.Info("Products fetched", zap.Int("count", len(products)))
	h.writeJSON(w, http.StatusOK, products)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.logger.Info("Fetching product by ID", zap.String("productId", id))

	product, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Warn("Product not found",
			zap.Error(err),
			zap.String("productId", id))
		h.writeError(w, http.StatusNotFound, "Product not found")
		return
	}

	h.logger.Info("Product retrieved", zap.String("productId", id))
	h.writeJSON(w, http.StatusOK, product)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.AuthUser)
	if !ok {
		h.logger.Warn("Unauthorized access attempt to create product")
		h.writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Invalid create product request body", zap.Error(err))
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	product, err := h.service.Create(r.Context(), req)
	if err != nil {
		h.logger.Warn("Failed to create product",
			zap.Error(err),
			zap.String("userId", user.UserID),
		)
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	h.logger.Info("Product created",
		zap.String("productId", product.ID),
		zap.String("userId", user.UserID),
	)
	h.writeJSON(w, http.StatusCreated, product)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Invalid update product request body",
			zap.Error(err),
			zap.String("productId", id))
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	product, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		h.logger.Warn("Failed to update product",
			zap.Error(err),
			zap.String("productId", id))
		h.writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.logger.Info("Product updated", zap.String("productId", id))
	h.writeJSON(w, http.StatusOK, product)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.logger.Info("Handling delete product request", zap.String("productId", id))

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.logger.Warn("Failed to delete product",
			zap.String("productId", id),
			zap.Error(err))
		h.writeError(w, http.StatusNotFound, "Product not found")
		return
	}

	h.logger.Info("Product deleted", zap.String("productId", id))
	h.writeJSON(w, http.StatusOK, map[string]string{"message": "Product deleted successfully"})
}

func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.logger.Info("Handling UploadImage request", zap.String("productId", id))

	// Parse multipart form — max 10MB di memory
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		h.logger.Warn("Failed to parse multipart form", zap.Error(err))
		h.writeError(w, http.StatusBadRequest, "Failed to parse form")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		h.logger.Warn("Failed to retrieve image file",
			zap.Error(err),
			zap.String("productId", id))
		h.writeError(w, http.StatusBadRequest, "Image file is required")
		return
	}
	defer file.Close()

	product, err := h.service.UploadImage(r.Context(), id, file, header)
	if err != nil {
		h.logger.Error("Failed to upload image",
			zap.String("productId", id),
			zap.Error(err))
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	imageURL := ""
	if product.ImageURL != nil {
		imageURL = *product.ImageURL
	}

	h.logger.Info("Product image uploaded",
		zap.String("productId", id),
		zap.String("imageUrl", imageURL))
	h.writeJSON(w, http.StatusOK, product)
}
