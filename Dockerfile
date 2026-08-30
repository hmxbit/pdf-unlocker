# Build stage
FROM golang:1.24-alpine AS builder

# Install git for fetching dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the application code
COPY . .

# Build the server binary
# We specify server.go specifically because there are multiple main files in the root
RUN go build -o pdf-unlocker-server server.go

# Final stage
FROM alpine:latest

# Install ca-certificates for potential HTTPS requests
RUN apk add --no-cache ca-certificates

# Set working directory
WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/pdf-unlocker-server .
# Copy the static HTML file
COPY --from=builder /app/index.html .

# Expose the port the server runs on
EXPOSE 3000

# Command to run the executable
CMD ["./pdf-unlocker-server"]
