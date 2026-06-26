FROM golang:1.26 AS builder

WORKDIR /app

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o eventkeeper ./cmd/api-server

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/eventkeeper .

ENTRYPOINT ["./eventkeeper"]