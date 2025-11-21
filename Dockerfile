FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o mt5-bridge ./cmd/bridge

FROM alpine
WORKDIR /app
COPY --from=builder /app/mt5-bridge .
CMD ["./mt5-bridge"]
