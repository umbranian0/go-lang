package orders

import (
	"context"
	"fmt"
	"strings"
	"time"

	"odcinterview/internal/integration"
)

type Logger interface {
	Printf(format string, args ...any)
}

type Service interface {
	CreateOrder(ctx context.Context, idempotencyKey string, req CreateOrderRequest) (CreateOrderResult, error)
	GetOrder(ctx context.Context, orderID string) (Order, error)
	ListOrders(ctx context.Context) ([]Order, error)
	UpdateOrder(ctx context.Context, orderID string, req UpdateOrderRequest) (Order, error)
	DeleteOrder(ctx context.Context, orderID string) error
}

type IDGenerator func() string
type Clock func() time.Time
type ServiceOption func(*CoreService)

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

type CoreService struct {
	repo       Repository
	sender     integration.Sender
	generateID IDGenerator
	clock      Clock
}

func NewService(repo Repository, sender integration.Sender, opts ...ServiceOption) *CoreService {
	service := &CoreService{
		repo:       repo,
		sender:     sender,
		generateID: defaultIDGenerator,
		clock:      time.Now,
	}

	for _, opt := range opts {
		opt(service)
	}

	return service
}

func WithIDGenerator(fn IDGenerator) ServiceOption {
	return func(service *CoreService) {
		if fn != nil {
			service.generateID = fn
		}
	}
}

func WithClock(fn Clock) ServiceOption {
	return func(service *CoreService) {
		if fn != nil {
			service.clock = fn
		}
	}
}

func (s *CoreService) CreateOrder(ctx context.Context, idempotencyKey string, req CreateOrderRequest) (CreateOrderResult, error) {
	trimmedKey := strings.TrimSpace(idempotencyKey)
	if trimmedKey == "" {
		return CreateOrderResult{}, ValidationError{Message: "missing idempotency key"}
	}

	if err := validateCreateOrderRequest(req); err != nil {
		return CreateOrderResult{}, err
	}

	existing, found, err := s.repo.FindByIdempotencyKey(ctx, trimmedKey)
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("check idempotency key: %w", err)
	}
	if found {
		return CreateOrderResult{Order: existing, Duplicate: true}, nil
	}

	lines, total := buildOrderLines("", req.Lines)
	order := Order{
		ID:             s.generateID(),
		CustomerID:     strings.TrimSpace(req.CustomerID),
		Total:          total,
		CreatedAt:      s.clock().UTC(),
		IdempotencyKey: trimmedKey,
		Lines:          make([]OrderLine, 0, len(lines)),
	}

	for _, line := range lines {
		line.OrderID = order.ID
		order.Lines = append(order.Lines, line)
	}

	err = s.repo.WithinTransaction(ctx, func(tx TxRepository) error {
		if err := tx.SaveOrder(ctx, order); err != nil {
			return err
		}
		for _, line := range order.Lines {
			if err := tx.SaveOrderLine(ctx, line); err != nil {
				return err
			}
		}
		return tx.SaveIdempotencyKey(ctx, trimmedKey, order.ID)
	})
	if err != nil {
		if err == ErrDuplicateIdempotencyKey {
			existing, found, lookupErr := s.repo.FindByIdempotencyKey(ctx, trimmedKey)
			if lookupErr != nil {
				return CreateOrderResult{}, fmt.Errorf("lookup duplicate order: %w", lookupErr)
			}
			if found {
				return CreateOrderResult{Order: existing, Duplicate: true}, nil
			}
		}
		return CreateOrderResult{}, fmt.Errorf("persist order: %w", err)
	}

	if s.sender != nil {
		if err := s.sender.SendOrder(ctx, integration.Order{ID: order.ID, Total: order.Total}); err != nil {
			return CreateOrderResult{}, fmt.Errorf("send order to ERP: %w", err)
		}
	}

	return CreateOrderResult{Order: order, Duplicate: false}, nil
}

func (s *CoreService) GetOrder(ctx context.Context, orderID string) (Order, error) {
	trimmedID := strings.TrimSpace(orderID)
	if trimmedID == "" {
		return Order{}, ValidationError{Message: "order_id is required"}
	}

	order, err := s.repo.GetByID(ctx, trimmedID)
	if err != nil {
		return Order{}, fmt.Errorf("get order %s: %w", trimmedID, err)
	}

	return order, nil
}

func (s *CoreService) ListOrders(ctx context.Context) ([]Order, error) {
	orders, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	return orders, nil
}

func (s *CoreService) UpdateOrder(ctx context.Context, orderID string, req UpdateOrderRequest) (Order, error) {
	trimmedID := strings.TrimSpace(orderID)
	if trimmedID == "" {
		return Order{}, ValidationError{Message: "order_id is required"}
	}
	if err := validateUpdateOrderRequest(req); err != nil {
		return Order{}, err
	}

	existing, err := s.repo.GetByID(ctx, trimmedID)
	if err != nil {
		return Order{}, fmt.Errorf("get order %s for update: %w", trimmedID, err)
	}

	lines, total := buildOrderLines(trimmedID, req.Lines)
	updated := Order{
		ID:             existing.ID,
		CustomerID:     strings.TrimSpace(req.CustomerID),
		Total:          total,
		CreatedAt:      existing.CreatedAt,
		IdempotencyKey: existing.IdempotencyKey,
		Lines:          lines,
	}

	err = s.repo.WithinTransaction(ctx, func(tx TxRepository) error {
		if err := tx.SaveOrder(ctx, updated); err != nil {
			return err
		}
		if err := tx.DeleteOrderLines(ctx, updated.ID); err != nil {
			return err
		}
		for _, line := range updated.Lines {
			if err := tx.SaveOrderLine(ctx, line); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Order{}, fmt.Errorf("update order %s: %w", trimmedID, err)
	}

	return updated, nil
}

func (s *CoreService) DeleteOrder(ctx context.Context, orderID string) error {
	trimmedID := strings.TrimSpace(orderID)
	if trimmedID == "" {
		return ValidationError{Message: "order_id is required"}
	}

	if err := s.repo.WithinTransaction(ctx, func(tx TxRepository) error {
		if err := tx.DeleteOrder(ctx, trimmedID); err != nil {
			return err
		}
		if err := tx.DeleteOrderLines(ctx, trimmedID); err != nil {
			return err
		}
		return tx.DeleteIdempotencyKeysByOrderID(ctx, trimmedID)
	}); err != nil {
		return fmt.Errorf("delete order %s: %w", trimmedID, err)
	}

	return nil
}

type LoggingService struct {
	next   Service
	logger Logger
}

func NewLoggingService(next Service, logger Logger) *LoggingService {
	return &LoggingService{next: next, logger: logger}
}

func (s *LoggingService) CreateOrder(ctx context.Context, idempotencyKey string, req CreateOrderRequest) (CreateOrderResult, error) {
	start := time.Now()
	result, err := s.next.CreateOrder(ctx, idempotencyKey, req)
	if s.logger != nil {
		s.logger.Printf(
			"operation=create_order customer_id=%s duplicate=%t duration=%s err=%v",
			req.CustomerID,
			result.Duplicate,
			time.Since(start),
			err,
		)
	}
	return result, err
}

func (s *LoggingService) GetOrder(ctx context.Context, orderID string) (Order, error) {
	start := time.Now()
	order, err := s.next.GetOrder(ctx, orderID)
	if s.logger != nil {
		s.logger.Printf(
			"operation=get_order order_id=%s duration=%s err=%v",
			orderID,
			time.Since(start),
			err,
		)
	}
	return order, err
}

func (s *LoggingService) ListOrders(ctx context.Context) ([]Order, error) {
	start := time.Now()
	orders, err := s.next.ListOrders(ctx)
	if s.logger != nil {
		s.logger.Printf(
			"operation=list_orders count=%d duration=%s err=%v",
			len(orders),
			time.Since(start),
			err,
		)
	}
	return orders, err
}

func (s *LoggingService) UpdateOrder(ctx context.Context, orderID string, req UpdateOrderRequest) (Order, error) {
	start := time.Now()
	order, err := s.next.UpdateOrder(ctx, orderID, req)
	if s.logger != nil {
		s.logger.Printf(
			"operation=update_order order_id=%s customer_id=%s duration=%s err=%v",
			orderID,
			req.CustomerID,
			time.Since(start),
			err,
		)
	}
	return order, err
}

func (s *LoggingService) DeleteOrder(ctx context.Context, orderID string) error {
	start := time.Now()
	err := s.next.DeleteOrder(ctx, orderID)
	if s.logger != nil {
		s.logger.Printf(
			"operation=delete_order order_id=%s duration=%s err=%v",
			orderID,
			time.Since(start),
			err,
		)
	}
	return err
}

func validateCreateOrderRequest(req CreateOrderRequest) error {
	return validateOrderInput(req.CustomerID, req.Lines)
}

func validateUpdateOrderRequest(req UpdateOrderRequest) error {
	return validateOrderInput(req.CustomerID, req.Lines)
}

func validateOrderInput(customerID string, lines []CreateOrderLineRequest) error {
	if strings.TrimSpace(customerID) == "" {
		return ValidationError{Message: "customer_id is required"}
	}
	if len(lines) == 0 {
		return ValidationError{Message: "at least one order line is required"}
	}

	for index, line := range lines {
		if strings.TrimSpace(line.SKU) == "" {
			return ValidationError{Message: fmt.Sprintf("line %d sku is required", index)}
		}
		if line.Qty <= 0 {
			return ValidationError{Message: fmt.Sprintf("line %d qty must be greater than zero", index)}
		}
		if line.UnitPrice <= 0 {
			return ValidationError{Message: fmt.Sprintf("line %d unit_price must be greater than zero", index)}
		}
	}

	return nil
}

func buildOrderLines(orderID string, lines []CreateOrderLineRequest) ([]OrderLine, float64) {
	builtLines := make([]OrderLine, 0, len(lines))
	var total float64

	for _, line := range lines {
		builtLine := OrderLine{
			OrderID:    orderID,
			SKU:        strings.TrimSpace(line.SKU),
			Qty:        line.Qty,
			UnitPrice:  line.UnitPrice,
			LineAmount: float64(line.Qty) * line.UnitPrice,
		}
		builtLines = append(builtLines, builtLine)
		total += builtLine.LineAmount
	}

	return builtLines, total
}

func defaultIDGenerator() string {
	return fmt.Sprintf("ORD-%d", time.Now().UnixNano())
}
