package orders

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	service Service
	timeout time.Duration
}

func NewHandler(service Service, timeout time.Duration) *Handler {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Handler{service: service, timeout: timeout}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/orders", h.handleOrders)
	mux.HandleFunc("/orders/", h.handleOrderByID)
}

func (h *Handler) handleOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.CreateOrder(w, r)
	case http.MethodGet:
		h.ListOrders(w, r)
	default:
		h.writeMethodNotAllowed(w, "GET, POST")
	}
}

func (h *Handler) handleOrderByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := orderIDFromPath(r.URL.Path); !ok {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetOrder(w, r)
	case http.MethodPut:
		h.UpdateOrder(w, r)
	case http.MethodDelete:
		h.DeleteOrder(w, r)
	default:
		h.writeMethodNotAllowed(w, "DELETE, GET, PUT")
	}
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeMethodNotAllowed(w, "POST")
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ResponseEnvelope{
			Error: &ErrorPayload{Code: "invalid_json", Message: "invalid request body"},
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	result, err := h.service.CreateOrder(ctx, r.Header.Get("Idempotency-Key"), req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	status := http.StatusCreated
	if result.Duplicate {
		status = http.StatusOK
	}

	writeJSON(w, status, ResponseEnvelope{Data: result})
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeMethodNotAllowed(w, "GET")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	orders, err := h.service.ListOrders(ctx)
	if err != nil {
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, ResponseEnvelope{Data: orders})
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeMethodNotAllowed(w, "GET")
		return
	}

	orderID, ok := orderIDFromPath(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	order, err := h.service.GetOrder(ctx, orderID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, ResponseEnvelope{Data: order})
}

func (h *Handler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.writeMethodNotAllowed(w, "PUT")
		return
	}

	orderID, ok := orderIDFromPath(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	var req UpdateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ResponseEnvelope{
			Error: &ErrorPayload{Code: "invalid_json", Message: "invalid request body"},
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	order, err := h.service.UpdateOrder(ctx, orderID, req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, ResponseEnvelope{Data: order})
}

func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.writeMethodNotAllowed(w, "DELETE")
		return
	}

	orderID, ok := orderIDFromPath(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	if err := h.service.DeleteOrder(ctx, orderID); err != nil {
		h.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeMethodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeJSON(w, http.StatusMethodNotAllowed, ResponseEnvelope{
		Error: &ErrorPayload{Code: "method_not_allowed", Message: "method not allowed"},
	})
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	var validationErr ValidationError
	switch {
	case errors.As(err, &validationErr):
		writeJSON(w, http.StatusBadRequest, ResponseEnvelope{
			Error: &ErrorPayload{Code: "validation_error", Message: validationErr.Error()},
		})
	case errors.Is(err, ErrOrderNotFound):
		writeJSON(w, http.StatusNotFound, ResponseEnvelope{
			Error: &ErrorPayload{Code: "not_found", Message: "order not found"},
		})
	case errors.Is(err, context.DeadlineExceeded):
		writeJSON(w, http.StatusGatewayTimeout, ResponseEnvelope{
			Error: &ErrorPayload{Code: "timeout", Message: "request timed out"},
		})
	default:
		writeJSON(w, http.StatusInternalServerError, ResponseEnvelope{
			Error: &ErrorPayload{Code: "internal_error", Message: "internal server error"},
		})
	}
}

func orderIDFromPath(path string) (string, bool) {
	const prefix = "/orders/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}

	orderID := strings.TrimSpace(strings.TrimPrefix(path, prefix))
	if orderID == "" || strings.Contains(orderID, "/") {
		return "", false
	}

	return orderID, true
}

func writeJSON(w http.ResponseWriter, status int, payload ResponseEnvelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
