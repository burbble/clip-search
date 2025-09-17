FROM golang:1.24.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/clip-search ./cmd/api/main.go

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/clip-search .
COPY .env .env

RUN adduser -D -g '' appuser && \
    chown -R appuser:appuser /app

USER appuser

CMD ["./clip-search"]
