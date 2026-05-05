# Multi-stage build for NodePulse
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build panel
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o nodepulse-panel .

# Build agent binaries for both platforms
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o nodepulse-agent-linux-amd64 ./cmd/agent/
RUN CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o nodepulse-agent-windows-amd64.exe ./cmd/agent/

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata sqlite

WORKDIR /app

# Copy panel binary
COPY --from=builder /build/nodepulse-panel /app/nodepulse-panel

# Copy agent binaries for download
COPY --from=builder /build/nodepulse-agent-linux-amd64 /app/agents/nodepulse-agent-linux-amd64
COPY --from=builder /build/nodepulse-agent-windows-amd64.exe /app/agents/nodepulse-agent-windows-amd64.exe

# Copy settings template
COPY settings.yaml /app/settings.yaml

# Create data directory
RUN mkdir -p /app/data

EXPOSE 5000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:5000/api/auth/me || exit 1

CMD ["/app/nodepulse-panel"]
