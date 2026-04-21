package validation

import "testing"

func TestFactoryGetAndValidatePT(t *testing.T) {
	factory := Factory{}

	strategy, err := factory.Get("PT")
	if err != nil {
		t.Fatalf("expected strategy, got %v", err)
	}

	err = strategy.Validate(CustomerInput{
		Name:    "Vasile",
		Email:   "vasile@example.com",
		Country: "PT",
		TaxID:   "123456789",
	})
	if err != nil {
		t.Fatalf("expected valid input, got %v", err)
	}
}

func TestFactoryReturnsUnsupportedCountry(t *testing.T) {
	factory := Factory{}

	if _, err := factory.Get("FR"); err == nil {
		t.Fatal("expected an error for unsupported country")
	}
}

func TestDEStrategyRejectsInvalidTaxID(t *testing.T) {
	strategy := DEStrategy{}

	err := strategy.Validate(CustomerInput{
		Name:    "Vasile",
		Email:   "vasile@example.com",
		Country: "DE",
		TaxID:   "123456",
	})
	if err == nil {
		t.Fatal("expected invalid DE tax id to fail")
	}
}
