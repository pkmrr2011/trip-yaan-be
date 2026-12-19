# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/tripyaan-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/tripyaan-seed ./cmd/seed

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H appuser

COPY --from=builder /bin/tripyaan-api /app/tripyaan-api
COPY --from=builder /bin/tripyaan-seed /app/tripyaan-seed

USER appuser
EXPOSE 8080
ENTRYPOINT ["/app/tripyaan-api"]
