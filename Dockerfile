# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy dependencies list and download
COPY go.mod go.sum ./
ENV GOTOOLCHAIN=auto
RUN go mod download

# Copy source code
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o ssh-portfolio .

# Run stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the built binary
COPY --from=builder /app/ssh-portfolio .

# Expose default SSH port
EXPOSE 2222

# Run as a non-root user for production security
RUN adduser -D -u 1000 appuser && chown -R appuser:appuser /app
USER appuser

# Data volume for SQLite DB and SSH host key
VOLUME ["/app/data"]

CMD ["./ssh-portfolio"]
