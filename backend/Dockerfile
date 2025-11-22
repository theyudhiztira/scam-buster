FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/api ./cmd/api

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bin/api .

ENV DB_HOST=localhost \
    DB_PORT=5432 \
    DB_USER=scambuster \
    DB_PASSWORD=scambuster_dev_pass \
    DB_NAME=scambuster \
    DB_SSLMODE=disable \
    SERVER_PORT=8080 \
    CACHE_TTL_HOURS=24 \
    MAX_REDIRECTS=10

EXPOSE 8080

CMD ["./api"]
