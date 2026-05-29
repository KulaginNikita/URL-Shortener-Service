FROM golang:1.25.7-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/shortener ./cmd/shortener

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/shortener .
COPY --from=builder /build/config/config.yml ./config/config.yml
COPY --from=builder /build/web ./web
COPY --from=builder /build/migrations ./migrations

EXPOSE 8080

CMD ["./shortener", "--config", "config/config.yml"]
