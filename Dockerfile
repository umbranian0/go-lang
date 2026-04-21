FROM golang:1.21-alpine AS base

WORKDIR /app

COPY go.mod ./
COPY README.md ./
COPY cmd ./cmd
COPY internal ./internal

FROM base AS tester

CMD ["go", "test", "./..."]

FROM base AS builder

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/ordersapi ./cmd/ordersapi

FROM gcr.io/distroless/static-debian12 AS runtime

WORKDIR /app

COPY --from=builder /out/ordersapi /app/ordersapi

EXPOSE 8080

ENTRYPOINT ["/app/ordersapi"]
