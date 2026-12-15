
# Stage 1: Build the Go application
FROM golang:1.26.4-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" \
    -o /out/backend .

# Stage 2: Lightweight runtime
FROM debian:bookworm-slim

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
    ca-certificates poppler-utils tzdata curl && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app /app
COPY --from=builder /out/backend /usr/local/bin/backend

RUN groupadd --system appuser && \
    useradd --system --gid appuser appuser && \
    mkdir -p /app/logs && \
    chown -R appuser:appuser /app

USER appuser

EXPOSE 8081

CMD ["/usr/local/bin/backend"]
