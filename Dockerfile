# ===========================
# 1. Build Stage
# ===========================
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git build-base

# Copy module file
COPY go.mod ./
RUN go mod tidy

# Copy source
COPY . .
RUN go mod tidy

# Build binary
RUN go build -o doctogram-backend ./main.go

# ===========================
# 2. Runtime Stage
# ===========================
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/doctogram-backend /app/doctogram-backend

EXPOSE 8000

CMD ["/app/doctogram-backend"]
