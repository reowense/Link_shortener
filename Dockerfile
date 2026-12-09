FROM golang:1.25.0-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/shortener

FROM alpine:3.21
RUN addgroup -g 10001 -S appgroup && \
    adduser -u 10001 -S appuser -G appgroup
WORKDIR /app
COPY --from=builder --chown=appuser:appgroup /app/server /app/server
USER appuser
EXPOSE 8080
CMD ["./server"]