# ODC Go Interview Practice Pack

This repository contains a small set of backend-focused Go exercises that map to common live-coding interview topics:

- layered HTTP API design
- handler/service/repository separation
- idempotency
- adapter and factory patterns
- worker pools
- retry logic
- middleware composition
- strategy-based validation

## Packages

- `cmd/ordersapi`: runnable HTTP server for the main orders CRUD exercise.
- `internal/orders`: cohesive ODC-style challenge with handler, service, repository, idempotency, timeout handling, ERP adapter integration, and logging decorator.
- `internal/integration`: factory and adapter examples for ERP, CRM, and Billing targets.
- `internal/validation`: country-specific validation using the strategy pattern.
- `internal/workerpool`: worker-pool exercise with context cancellation support.
- `internal/retry`: retry helper with permanent-error support.
- `internal/middleware`: HTTP middleware chain for logging and API-key authentication.

## Run

Start the sample API:

```powershell
go run ./cmd/ordersapi
```

## Orders API

Available endpoints:

- `POST /orders`
- `GET /orders`
- `GET /orders/{id}`
- `PUT /orders/{id}`
- `DELETE /orders/{id}`

Create an order:

```powershell
Invoke-RestMethod `
  -Method Post `
  -Uri http://localhost:8080/orders `
  -Headers @{ "Idempotency-Key" = "demo-1" } `
  -ContentType "application/json" `
  -Body '{"customer_id":"cust-1","lines":[{"sku":"SKU-1","qty":2,"unit_price":19.95}]}'
```

List orders:

```powershell
Invoke-RestMethod -Method Get -Uri http://localhost:8080/orders
```

Get a single order:

```powershell
Invoke-RestMethod -Method Get -Uri http://localhost:8080/orders/ORD-1
```

Update an order:

```powershell
Invoke-RestMethod `
  -Method Put `
  -Uri http://localhost:8080/orders/ORD-1 `
  -ContentType "application/json" `
  -Body '{"customer_id":"cust-2","lines":[{"sku":"SKU-9","qty":3,"unit_price":12.50}]}'
```

Delete an order:

```powershell
Invoke-RestMethod -Method Delete -Uri http://localhost:8080/orders/ORD-1
```

Run the full practice suite:

```powershell
go test ./...
```

Run everything in Docker:

```powershell
docker compose run --rm tests
docker compose up --build api
```

## Interview Use

The main exercise is intentionally stronger than a toy example, but it still leaves room for discussion:

- create requests are idempotent and return the stored order for duplicate submissions
- the order is persisted before the outbound ERP call
- update and delete currently affect the local repository only; in a production system, integration side effects would usually move to an outbox or asynchronous workflow

That trade-off is deliberate because it creates useful architecture discussion during the interview.
