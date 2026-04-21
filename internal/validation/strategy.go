package validation

import (
	"errors"
	"fmt"
	"strings"
)

type CustomerInput struct {
	Name    string
	Email   string
	Country string
	TaxID   string
}

type Strategy interface {
	Validate(input CustomerInput) error
}

type PTStrategy struct{}

func (PTStrategy) Validate(input CustomerInput) error {
	if err := validateRequired(input); err != nil {
		return err
	}
	if len(strings.TrimSpace(input.TaxID)) != 9 {
		return errors.New("PT tax id must have 9 digits")
	}
	return nil
}

type DEStrategy struct{}

func (DEStrategy) Validate(input CustomerInput) error {
	if err := validateRequired(input); err != nil {
		return err
	}
	if !strings.HasPrefix(strings.ToUpper(strings.TrimSpace(input.TaxID)), "DE") {
		return errors.New("DE tax id must start with DE")
	}
	return nil
}

type Factory struct{}

func (Factory) Get(country string) (Strategy, error) {
	switch strings.ToUpper(strings.TrimSpace(country)) {
	case "PT":
		return PTStrategy{}, nil
	case "DE":
		return DEStrategy{}, nil
	default:
		return nil, fmt.Errorf("unsupported country: %s", country)
	}
}

func validateRequired(input CustomerInput) error {
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Email) == "" {
		return errors.New("name and email are required")
	}
	return nil
}
