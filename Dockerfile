# Build Stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Download dependencies
COPY go.mod ./
# COPY go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o meddoc ./cmd/api

# Run Stage
FROM gcr.io/distroless/static-debian12

WORKDIR /

COPY --from=builder /app/meddoc /meddoc

EXPOSE 8080

CMD ["/meddoc"]
