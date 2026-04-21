package orders

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
)

var (
	ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")
	ErrOrderNotFound           = errors.New("order not found")
)

type Repository interface {
	FindByIdempotencyKey(ctx context.Context, key string) (Order, bool, error)
	GetByID(ctx context.Context, orderID string) (Order, error)
	List(ctx context.Context) ([]Order, error)
	WithinTransaction(ctx context.Context, fn func(TxRepository) error) error
}

type TxRepository interface {
	SaveOrder(ctx context.Context, order Order) error
	SaveOrderLine(ctx context.Context, line OrderLine) error
	DeleteOrder(ctx context.Context, orderID string) error
	DeleteOrderLines(ctx context.Context, orderID string) error
	SaveIdempotencyKey(ctx context.Context, key string, orderID string) error
	DeleteIdempotencyKeysByOrderID(ctx context.Context, orderID string) error
}

type InMemoryRepository struct {
	mu     sync.RWMutex
	orders map[string]Order
	lines  map[string][]OrderLine
	keys   map[string]string
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		orders: make(map[string]Order),
		lines:  make(map[string][]OrderLine),
		keys:   make(map[string]string),
	}
}

func (r *InMemoryRepository) FindByIdempotencyKey(ctx context.Context, key string) (Order, bool, error) {
	select {
	case <-ctx.Done():
		return Order{}, false, ctx.Err()
	default:
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	orderID, ok := r.keys[key]
	if !ok {
		return Order{}, false, nil
	}

	order, ok := r.orders[orderID]
	if !ok {
		return Order{}, false, fmt.Errorf("order %s not found for idempotency key: %w", orderID, ErrOrderNotFound)
	}

	return copyOrder(order, r.lines[orderID]), true, nil
}

func (r *InMemoryRepository) GetByID(ctx context.Context, orderID string) (Order, error) {
	select {
	case <-ctx.Done():
		return Order{}, ctx.Err()
	default:
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.orders[orderID]
	if !ok {
		return Order{}, fmt.Errorf("order %s: %w", orderID, ErrOrderNotFound)
	}

	return copyOrder(order, r.lines[orderID]), nil
}

func (r *InMemoryRepository) List(ctx context.Context) ([]Order, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]Order, 0, len(r.orders))
	for orderID, order := range r.orders {
		orders = append(orders, copyOrder(order, r.lines[orderID]))
	}

	sort.Slice(orders, func(i, j int) bool {
		if orders[i].CreatedAt.Equal(orders[j].CreatedAt) {
			return orders[i].ID < orders[j].ID
		}
		return orders[i].CreatedAt.Before(orders[j].CreatedAt)
	})

	return orders, nil
}

func (r *InMemoryRepository) WithinTransaction(ctx context.Context, fn func(TxRepository) error) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	tx := &memoryTxRepository{
		orders: cloneOrders(r.orders),
		lines:  cloneLines(r.lines),
		keys:   cloneKeys(r.keys),
	}

	if err := fn(tx); err != nil {
		return err
	}

	r.orders = tx.orders
	r.lines = tx.lines
	r.keys = tx.keys
	return nil
}

type memoryTxRepository struct {
	orders map[string]Order
	lines  map[string][]OrderLine
	keys   map[string]string
}

func (r *memoryTxRepository) SaveOrder(ctx context.Context, order Order) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	r.orders[order.ID] = order
	return nil
}

func (r *memoryTxRepository) SaveOrderLine(ctx context.Context, line OrderLine) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	r.lines[line.OrderID] = append(r.lines[line.OrderID], line)
	return nil
}

func (r *memoryTxRepository) DeleteOrder(ctx context.Context, orderID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if _, exists := r.orders[orderID]; !exists {
		return fmt.Errorf("order %s: %w", orderID, ErrOrderNotFound)
	}

	delete(r.orders, orderID)
	return nil
}

func (r *memoryTxRepository) DeleteOrderLines(ctx context.Context, orderID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	delete(r.lines, orderID)
	return nil
}

func (r *memoryTxRepository) SaveIdempotencyKey(ctx context.Context, key string, orderID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if _, exists := r.keys[key]; exists {
		return ErrDuplicateIdempotencyKey
	}

	r.keys[key] = orderID
	return nil
}

func (r *memoryTxRepository) DeleteIdempotencyKeysByOrderID(ctx context.Context, orderID string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	for key, storedOrderID := range r.keys {
		if storedOrderID == orderID {
			delete(r.keys, key)
		}
	}

	return nil
}

func copyOrder(order Order, lines []OrderLine) Order {
	order.Lines = append([]OrderLine(nil), lines...)
	return order
}

func cloneOrders(src map[string]Order) map[string]Order {
	dst := make(map[string]Order, len(src))
	for key, value := range src {
		value.Lines = append([]OrderLine(nil), value.Lines...)
		dst[key] = value
	}
	return dst
}

func cloneLines(src map[string][]OrderLine) map[string][]OrderLine {
	dst := make(map[string][]OrderLine, len(src))
	for key, value := range src {
		dst[key] = append([]OrderLine(nil), value...)
	}
	return dst
}

func cloneKeys(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}
