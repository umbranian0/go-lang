package orders

import "time"

type CreateOrderRequest struct {
	CustomerID string                   `json:"customer_id"`
	Lines      []CreateOrderLineRequest `json:"lines"`
}

type CreateOrderLineRequest struct {
	SKU       string  `json:"sku"`
	Qty       int     `json:"qty"`
	UnitPrice float64 `json:"unit_price"`
}

type UpdateOrderRequest struct {
	CustomerID string                   `json:"customer_id"`
	Lines      []UpdateOrderLineRequest `json:"lines"`
}

type UpdateOrderLineRequest = CreateOrderLineRequest

type Order struct {
	ID             string      `json:"id"`
	CustomerID     string      `json:"customer_id"`
	Total          float64     `json:"total"`
	Lines          []OrderLine `json:"lines"`
	CreatedAt      time.Time   `json:"created_at"`
	IdempotencyKey string      `json:"-"`
}

type OrderLine struct {
	OrderID    string  `json:"order_id"`
	SKU        string  `json:"sku"`
	Qty        int     `json:"qty"`
	UnitPrice  float64 `json:"unit_price"`
	LineAmount float64 `json:"line_amount"`
}

type CreateOrderResult struct {
	Order     Order `json:"order"`
	Duplicate bool  `json:"duplicate"`
}

type ResponseEnvelope struct {
	Data  any           `json:"data,omitempty"`
	Error *ErrorPayload `json:"error,omitempty"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
