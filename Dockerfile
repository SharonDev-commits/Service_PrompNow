# syntax=docker/dockerfile:1

# ---- Stage 1: Builder ----
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download 2>/dev/null || true

COPY . .
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/api ./cmd/api

# ---- Stage 2: Runner (imagem mínima, sem shell, sem root) ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /app/bin/api .

USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/api"]
