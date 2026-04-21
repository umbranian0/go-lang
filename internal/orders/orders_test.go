package orders

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"odcinterview/internal/integration"
)

type fakeSender struct {
	calls  int
	orders []integration.Order
	err    error
}

func (s *fakeSender) SendOrder(ctx context.Context, order integration.Order) error {
	s.calls++
	s.orders = append(s.orders, order)
	return s.err
}

type fakeLogger struct {
	entries []string
}

func (l *fakeLogger) Printf(format string, args ...any) {
	l.entries = append(l.entries, format)
}

type responseEnvelope[T any] struct {
	Data  T             `json:"data"`
	Error *ErrorPayload `json:"error"`
}

func TestServiceCreateOrderCreatesAndSendsOrder(t *testing.T) {
	repo := NewInMemoryRepository()
	sender := &fakeSender{}
	service := NewService(
		repo,
		sender,
		WithIDGenerator(func() string { return "ORD-1" }),
		WithClock(func() time.Time { return time.Date(2026, 4, 9, 10, 0, 0, 0, time.UTC) }),
	)

	result, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines: []CreateOrderLineRequest{
			{SKU: "SKU-1", Qty: 2, UnitPrice: 10},
			{SKU: "SKU-2", Qty: 1, UnitPrice: 5},
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Duplicate {
		t.Fatal("expected a new order, got duplicate")
	}

	if result.Order.Total != 25 {
		t.Fatalf("expected total 25, got %f", result.Order.Total)
	}

	if sender.calls != 1 {
		t.Fatalf("expected sender to be called once, got %d", sender.calls)
	}
}

func TestServiceCreateOrderIsIdempotent(t *testing.T) {
	repo := NewInMemoryRepository()
	sender := &fakeSender{}
	service := NewService(repo, sender, WithIDGenerator(func() string { return "ORD-1" }))

	req := CreateOrderRequest{
		CustomerID: "cust-1",
		Lines: []CreateOrderLineRequest{
			{SKU: "SKU-1", Qty: 1, UnitPrice: 10},
		},
	}

	first, err := service.CreateOrder(context.Background(), "idem-1", req)
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}

	second, err := service.CreateOrder(context.Background(), "idem-1", req)
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}

	if first.Order.ID != second.Order.ID {
		t.Fatalf("expected same order id, got %s and %s", first.Order.ID, second.Order.ID)
	}

	if !second.Duplicate {
		t.Fatal("expected second call to be marked as duplicate")
	}

	if sender.calls != 1 {
		t.Fatalf("expected sender to be called once, got %d", sender.calls)
	}
}

func TestServiceCRUDLifecycle(t *testing.T) {
	repo := NewInMemoryRepository()
	sender := &fakeSender{}
	service := NewService(
		repo,
		sender,
		WithIDGenerator(func() string { return "ORD-1" }),
		WithClock(func() time.Time { return time.Date(2026, 4, 9, 10, 0, 0, 0, time.UTC) }),
	)

	created, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines:      []CreateOrderLineRequest{{SKU: "SKU-1", Qty: 2, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	listed, err := service.ListOrders(context.Background())
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected 1 order, got %d", len(listed))
	}

	fetched, err := service.GetOrder(context.Background(), created.Order.ID)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if fetched.Total != 20 {
		t.Fatalf("expected total 20, got %f", fetched.Total)
	}

	updated, err := service.UpdateOrder(context.Background(), created.Order.ID, UpdateOrderRequest{
		CustomerID: "cust-2",
		Lines:      []UpdateOrderLineRequest{{SKU: "SKU-9", Qty: 3, UnitPrice: 7}},
	})
	if err != nil {
		t.Fatalf("update order: %v", err)
	}
	if updated.CustomerID != "cust-2" {
		t.Fatalf("expected updated customer, got %s", updated.CustomerID)
	}
	if updated.Total != 21 {
		t.Fatalf("expected updated total 21, got %f", updated.Total)
	}

	fetched, err = service.GetOrder(context.Background(), created.Order.ID)
	if err != nil {
		t.Fatalf("get updated order: %v", err)
	}
	if len(fetched.Lines) != 1 || fetched.Lines[0].SKU != "SKU-9" {
		t.Fatalf("expected updated lines, got %+v", fetched.Lines)
	}

	if sender.calls != 1 {
		t.Fatalf("expected sender to be called once on create, got %d", sender.calls)
	}

	if err := service.DeleteOrder(context.Background(), created.Order.ID); err != nil {
		t.Fatalf("delete order: %v", err)
	}

	_, err = service.GetOrder(context.Background(), created.Order.ID)
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("expected not found after delete, got %v", err)
	}

	listed, err = service.ListOrders(context.Background())
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	if len(listed) != 0 {
		t.Fatalf("expected no orders after delete, got %d", len(listed))
	}
}

func TestLoggingServiceWritesLogEntry(t *testing.T) {
	repo := NewInMemoryRepository()
	sender := &fakeSender{}
	core := NewService(repo, sender, WithIDGenerator(func() string { return "ORD-1" }))
	logger := &fakeLogger{}
	service := NewLoggingService(core, logger)

	_, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines:      []CreateOrderLineRequest{{SKU: "SKU-1", Qty: 1, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(logger.entries) != 1 {
		t.Fatalf("expected one log entry, got %d", len(logger.entries))
	}
}

func TestHandlerCreateOrderReturnsCreated(t *testing.T) {
	repo := NewInMemoryRepository()
	sender := &fakeSender{}
	service := NewService(repo, sender, WithIDGenerator(func() string { return "ORD-1" }))
	handler := NewHandler(service, time.Second)

	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"customer_id":"cust-1","lines":[{"sku":"SKU-1","qty":2,"unit_price":10}]}`))
	req.Header.Set("Idempotency-Key", "idem-1")
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	handler.CreateOrder(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.Code)
	}

	var body responseEnvelope[CreateOrderResult]
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body.Data.Order.ID != "ORD-1" {
		t.Fatalf("expected ORD-1, got %s", body.Data.Order.ID)
	}
	if body.Data.Duplicate {
		t.Fatal("expected non-duplicate response")
	}
	if body.Error != nil {
		t.Fatalf("expected nil error, got %+v", body.Error)
	}
}

func TestHandlerListOrdersReturnsOK(t *testing.T) {
	repo := NewInMemoryRepository()
	service := NewService(repo, &fakeSender{}, WithIDGenerator(func() string { return "ORD-1" }))
	handler := NewHandler(service, time.Second)

	_, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines:      []CreateOrderLineRequest{{SKU: "SKU-1", Qty: 1, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("seed order: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	resp := httptest.NewRecorder()

	handler.ListOrders(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	var body responseEnvelope[[]Order]
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(body.Data) != 1 {
		t.Fatalf("expected 1 order, got %d", len(body.Data))
	}
}

func TestHandlerGetOrderReturnsOrder(t *testing.T) {
	repo := NewInMemoryRepository()
	service := NewService(repo, &fakeSender{}, WithIDGenerator(func() string { return "ORD-1" }))
	handler := NewHandler(service, time.Second)

	created, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines:      []CreateOrderLineRequest{{SKU: "SKU-1", Qty: 1, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("seed order: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/orders/"+created.Order.ID, nil)
	resp := httptest.NewRecorder()

	handler.GetOrder(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	var body responseEnvelope[Order]
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data.ID != created.Order.ID {
		t.Fatalf("expected %s, got %s", created.Order.ID, body.Data.ID)
	}
}

func TestHandlerUpdateOrderReturnsUpdatedOrder(t *testing.T) {
	repo := NewInMemoryRepository()
	service := NewService(repo, &fakeSender{}, WithIDGenerator(func() string { return "ORD-1" }))
	handler := NewHandler(service, time.Second)

	created, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines:      []CreateOrderLineRequest{{SKU: "SKU-1", Qty: 1, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("seed order: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/orders/"+created.Order.ID, strings.NewReader(`{"customer_id":"cust-2","lines":[{"sku":"SKU-9","qty":2,"unit_price":12}]}`))
	resp := httptest.NewRecorder()

	handler.UpdateOrder(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}

	var body responseEnvelope[Order]
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data.CustomerID != "cust-2" {
		t.Fatalf("expected updated customer, got %s", body.Data.CustomerID)
	}
	if body.Data.Total != 24 {
		t.Fatalf("expected total 24, got %f", body.Data.Total)
	}
}

func TestHandlerDeleteOrderReturnsNoContent(t *testing.T) {
	repo := NewInMemoryRepository()
	service := NewService(repo, &fakeSender{}, WithIDGenerator(func() string { return "ORD-1" }))
	handler := NewHandler(service, time.Second)

	created, err := service.CreateOrder(context.Background(), "idem-1", CreateOrderRequest{
		CustomerID: "cust-1",
		Lines:      []CreateOrderLineRequest{{SKU: "SKU-1", Qty: 1, UnitPrice: 10}},
	})
	if err != nil {
		t.Fatalf("seed order: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/orders/"+created.Order.ID, nil)
	resp := httptest.NewRecorder()

	handler.DeleteOrder(resp, req)

	if resp.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.Code)
	}

	_, err = service.GetOrder(context.Background(), created.Order.ID)
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("expected deleted order to be gone, got %v", err)
	}
}

func TestHandlerReturnsBadRequestOnInvalidJSON(t *testing.T) {
	handler := NewHandler(NewService(NewInMemoryRepository(), &fakeSender{}), time.Second)

	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader("{invalid"))
	req.Header.Set("Idempotency-Key", "idem-1")
	resp := httptest.NewRecorder()

	handler.CreateOrder(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.Code)
	}
}
