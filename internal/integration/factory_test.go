package integration

import (
	"context"
	"testing"
)

type fakeLegacyERP struct {
	documentID string
	amount     float64
	calls      int
}

func (f *fakeLegacyERP) Push(ctx context.Context, documentID string, amount float64) error {
	f.documentID = documentID
	f.amount = amount
	f.calls++
	return nil
}

func TestFactoryReturnsERPAdapter(t *testing.T) {
	legacy := &fakeLegacyERP{}
	factory := Factory{ERP: legacy}

	sender, err := factory.New("erp")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := sender.SendOrder(context.Background(), Order{ID: "ORD-1", Total: 50.25}); err != nil {
		t.Fatalf("expected send to succeed, got %v", err)
	}

	if legacy.calls != 1 {
		t.Fatalf("expected 1 call, got %d", legacy.calls)
	}

	if legacy.documentID != "ORD-1" || legacy.amount != 50.25 {
		t.Fatalf("adapter mapped unexpected values: id=%s amount=%f", legacy.documentID, legacy.amount)
	}
}

func TestFactoryReturnsUnsupportedTarget(t *testing.T) {
	factory := Factory{}

	if _, err := factory.New("unknown"); err == nil {
		t.Fatal("expected an error for unsupported target")
	}
}
