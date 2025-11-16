# Build stage
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o pc-monitor-agent ./cmd/agent

# Frontend build stage
FROM node:18-alpine AS frontend-builder

WORKDIR /web

# Copy package files
COPY web/package*.json ./
RUN npm install

# Copy frontend source
COPY web/ .

# Build frontend
RUN npm run build

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/pc-monitor-agent .

# Copy the frontend build
COPY --from=frontend-builder /web/dist ./web/dist

# Create config directory
RUN mkdir -p /etc/pc-monitor-agent

# Expose port
EXPOSE 8080

# Run the application
CMD ["./pc-monitor-agent"]