# ── Stage 1: build ───────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache dependency downloads before copying source
COPY go.mod go.sum ./
RUN go mod download

# Copy source and compile a statically-linked binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o ticket-system .

# ── Stage 2: minimal runtime image ───────────────────────────────────────────
FROM alpine:3.20

# Create a non-root user for security
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app
COPY --from=builder /app/ticket-system .

USER appuser

EXPOSE 8080

CMD ["./ticket-system"]
