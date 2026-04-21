package integration

import (
	"context"
	"fmt"
	"strings"
)

type Order struct {
	ID    string
	Total float64
}

type Sender interface {
	SendOrder(ctx context.Context, order Order) error
}

type LegacyERP interface {
	Push(ctx context.Context, documentID string, amount float64) error
}

type ERPAdapter struct {
	legacy LegacyERP
}

func NewERPAdapter(legacy LegacyERP) *ERPAdapter {
	return &ERPAdapter{legacy: legacy}
}

func (a *ERPAdapter) SendOrder(ctx context.Context, order Order) error {
	if a == nil || a.legacy == nil {
		return fmt.Errorf("erp adapter: missing legacy client")
	}

	return a.legacy.Push(ctx, order.ID, order.Total)
}

type CRMClient struct{}

func (CRMClient) SendOrder(ctx context.Context, order Order) error {
	return nil
}

type BillingClient struct{}

func (BillingClient) SendOrder(ctx context.Context, order Order) error {
	return nil
}

type Factory struct {
	ERP     LegacyERP
	CRM     Sender
	Billing Sender
}

func (f Factory) New(target string) (Sender, error) {
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "erp":
		if f.ERP == nil {
			return nil, fmt.Errorf("erp sender is not configured")
		}
		return NewERPAdapter(f.ERP), nil
	case "crm":
		if f.CRM != nil {
			return f.CRM, nil
		}
		return CRMClient{}, nil
	case "billing":
		if f.Billing != nil {
			return f.Billing, nil
		}
		return BillingClient{}, nil
	default:
		return nil, fmt.Errorf("unsupported integration target: %s", target)
	}
}
