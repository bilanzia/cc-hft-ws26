# ==========================================
# Build-Stage
# ==========================================
FROM golang:1.27-alpine AS builder

ENV CGO_ENABLED=0

WORKDIR /build

COPY go.mod go.sum* ./
COPY main.go ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod tidy && go mod download

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags="-w -s" -o /hello-observability main.go

# ==========================================
# Run-Stage (Minimal & Non-Root)
# ==========================================
FROM alpine:3.24

LABEL org.opencontainers.image.title="Hello Observability Service" \
      org.opencontainers.image.description="Go Demo Service for Logs, Metrics, Traces & Golden Signals"

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /hello-observability ./hello-observability
RUN chown appuser:appgroup ./hello-observability

USER appuser

EXPOSE 8080

CMD ["./hello-observability"]
