package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"odcinterview/internal/integration"
	"odcinterview/internal/orders"
)

type demoLegacyERP struct{}

func (demoLegacyERP) Push(ctx context.Context, documentID string, amount float64) error {
	log.Printf("legacy ERP push document_id=%s amount=%.2f", documentID, amount)
	return nil
}

func main() {
	repo := orders.NewInMemoryRepository()

	factory := integration.Factory{
		ERP: demoLegacyERP{},
	}

	sender, err := factory.New("erp")
	if err != nil {
		log.Fatal(err)
	}

	service := orders.NewService(repo, sender)
	loggedService := orders.NewLoggingService(service, log.Default())
	handler := orders.NewHandler(loggedService, 2*time.Second)

	mux := http.NewServeMux()
	handler.Register(mux)

	log.Println("orders API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
