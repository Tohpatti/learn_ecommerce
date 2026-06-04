package order

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"order-service/internal/config"
	"order-service/internal/messaging"
)

type Service struct {
	repo      *Repository
	publisher *messaging.Publisher
	cfg       *config.Config
}

func NewService(
	repo *Repository,
	publisher *messaging.Publisher,
	cfg *config.Config,
) *Service {
	return &Service{repo: repo, publisher: publisher, cfg: cfg}
}

// fetchProduct — call product-service untuk validasi & ambil detail product
func (s *Service) fetchProduct(ctx context.Context, productID string) (*ProductDetail, error) {
	url := fmt.Sprintf("%s/products/%s", s.cfg.ProductServiceURL, productID)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call product service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("product %s not found", productID)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product service returned %d", resp.StatusCode)
	}

	var product ProductDetail
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, fmt.Errorf("failed to decode product: %w", err)
	}

	return &product, nil
}

func toResponse(o *Order, items []OrderItem) OrderResponse {
	itemResponses := make([]OrderItemResponse, 0, len(items))
	for _, i := range items {
		itemResponses = append(itemResponses, OrderItemResponse{
			ID:          i.ID,
			ProductID:   i.ProductID,
			ProductName: i.ProductName,
			Price:       i.Price,
			Quantity:    i.Quantity,
			Subtotal:    i.Subtotal,
		})
	}

	return OrderResponse{
		ID:          o.ID,
		UserID:      o.UserID,
		Status:      o.Status,
		TotalAmount: o.TotalAmount,
		Items:       itemResponses,
		CreatedAt:   o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func (s *Service) CreateOrder(
	ctx context.Context,
	userID string,
	req CreateOrderRequest,
) (*OrderResponse, error) {
	// 1. Validasi request
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("order must have at least one item")
	}

	// 2. Validasi setiap product & cek stock
	var orderItems []OrderItem
	var totalAmount float64

	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be greater than 0")
		}

		product, err := s.fetchProduct(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}

		if product.Stock < item.Quantity {
			return nil, fmt.Errorf(
				"insufficient stock for product %s (available: %d, requested: %d)",
				product.Name, product.Stock, item.Quantity,
			)
		}

		subtotal := product.Price * float64(item.Quantity)
		totalAmount += subtotal

		orderItems = append(orderItems, OrderItem{
			ProductID:   product.ID,
			ProductName: product.Name,
			Price:       product.Price,
			Quantity:    item.Quantity,
			Subtotal:    subtotal,
		})
	}

	// 3. Buat order di DB
	order, err := s.repo.CreateOrder(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 4. Buat order items di DB
	items, err := s.repo.CreateOrderItems(ctx, order.ID, orderItems)
	if err != nil {
		return nil, err
	}

	// 5. Update total amount
	if err := s.repo.UpdateTotalAmount(ctx, order.ID, totalAmount); err != nil {
		return nil, err
	}
	order.TotalAmount = totalAmount

	// 6. Publish event ke RabbitMQ
	eventPayload := OrderCreatedEvent{
		OrderID: order.ID,
	}
	for _, item := range items {
		eventPayload.Items = append(eventPayload.Items, OrderItemPayload{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	if err := s.publisher.Publish(
		ctx,
		messaging.EventOrderCreated,
		eventPayload,
	); err != nil {
		// Log tapi tidak fail — order sudah terbuat
		fmt.Printf("Warning: failed to publish order.created event: %v\n", err)
	}

	resp := toResponse(order, items)
	return &resp, nil
}

func (s *Service) GetMyOrders(
	ctx context.Context,
	userID string,
) ([]OrderResponse, error) {
	orders, err := s.repo.FindOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := make([]OrderResponse, 0, len(orders))
	for _, o := range orders {
		items, err := s.repo.FindItemsByOrderID(ctx, o.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, toResponse(&o, items))
	}

	return result, nil
}

func (s *Service) GetOrderByID(
	ctx context.Context,
	orderID string,
	userID string,
) (*OrderResponse, error) {
	o, err := s.repo.FindOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found")
	}

	// Pastikan order milik user yang request
	if o.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	items, err := s.repo.FindItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	resp := toResponse(o, items)
	return &resp, nil
}

func (s *Service) CancelOrder(
	ctx context.Context,
	orderID string,
	userID string,
) (*OrderResponse, error) {
	o, err := s.repo.FindOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found")
	}

	// Pastikan order milik user yang request
	if o.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	// Hanya order PENDING yang bisa di-cancel
	if o.Status != StatusPending {
		return nil, fmt.Errorf(
			"order cannot be cancelled — current status: %s", o.Status,
		)
	}

	if err := s.repo.UpdateOrderStatus(ctx, orderID, StatusCancelled); err != nil {
		return nil, err
	}

	o.Status = StatusCancelled
	items, err := s.repo.FindItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	resp := toResponse(o, items)
	return &resp, nil
}
