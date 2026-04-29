FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o cache-service .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/cache-service .

EXPOSE 8083

ENV SERVICE_NAME=cache-service
ENV SERVICE_PORT=8083
ENV REDIS_HOST=redis
ENV REDIS_PORT=6379
ENV REDIS_PASSWORD=
ENV REDIS_DB=0

CMD ["./cache-service"]
