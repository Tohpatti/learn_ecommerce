package order

// Request
type CreateOrderRequest struct {
	Items []CreateOrderItemRequest `json:"items"`
}

type CreateOrderItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

// Response
type OrderResponse struct {
	ID          string              `json:"id"`
	UserID      string              `json:"userId"`
	Status      OrderStatus         `json:"status"`
	TotalAmount float64             `json:"totalAmount"`
	Items       []OrderItemResponse `json:"items"`
	CreatedAt   string              `json:"createdAt"`
	UpdatedAt   string              `json:"updatedAt"`
}

type OrderItemResponse struct {
	ID          string  `json:"id"`
	ProductID   string  `json:"productId"`
	ProductName string  `json:"productName"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Subtotal    float64 `json:"subtotal"`
}

// Internal — untuk komunikasi dengan product-service
type ProductDetail struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// Event payload untuk RabbitMQ
type OrderCreatedEvent struct {
	OrderID string             `json:"orderId"`
	Items   []OrderItemPayload `json:"items"`
}

type OrderItemPayload struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}