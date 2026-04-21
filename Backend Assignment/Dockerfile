# Build stage
FROM golang:1.22-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o rate-limited-api ./cmd/main.go

# Final stage
FROM alpine:latest

# Add ca-certificates in case you need HTTPS calls
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the pre-built binary file from the previous stage
COPY --from=builder /app/rate-limited-api .

# Expose port (adjust if your app uses a different port, commonly 8080)
EXPOSE 8080

# Command to run the executable
CMD ["./rate-limited-api"]
