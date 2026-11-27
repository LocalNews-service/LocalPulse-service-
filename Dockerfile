# PolskaPuls — jeden obraz: frontend Vue zbudowany przez Vite i brama Go,
# która serwuje statyczny build oraz API pod tym samym adresem (port 8080).
# Dzięki temu /login, /register i /ads działają po odświeżeniu strony,
# a przeglądarka rozmawia tylko z jednym hostem.

FROM node:22-alpine AS web

WORKDIR /web

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build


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
COPY --from=web --chown=app:app /web/dist /app/public
COPY --chown=app:app db/migrations /app/migrations

ENV HTTP_ADDR=:8080 \
    MIGRATIONS_DIR=/app/migrations \
    STATIC_DIR=/app/public

USER app

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -qO- "http://127.0.0.1:8080/health" > /dev/null || exit 1

ENTRYPOINT ["/app/service"]
