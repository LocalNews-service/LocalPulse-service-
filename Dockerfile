FROM golang:1.23-alpine AS builder

WORKDIR /src

ENV CGO_ENABLED=0 GOOS=linux

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

ARG SERVICE=gateway
RUN go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/${SERVICE}

FROM alpine:3.20 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S -G app app

WORKDIR /app

COPY --from=builder /out/service /app/service
COPY --chown=app:app db/migrations /app/migrations

ENV HTTP_ADDR=:8080 \
    MIGRATIONS_DIR=/app/migrations

USER app

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -qO- "http://127.0.0.1:8080/health" > /dev/null || exit 1

ENTRYPOINT ["/app/service"]
