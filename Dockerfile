# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /workspace

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build the binary
COPY . ./
RUN go build -o /usr/local/bin/rest-api ./cmd/api

# Runtime stage
FROM alpine:3.18
RUN apk add --no-cache ca-certificates

COPY --from=builder /usr/local/bin/rest-api /usr/local/bin/rest-api

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/rest-api"]
