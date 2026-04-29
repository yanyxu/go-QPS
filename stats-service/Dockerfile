FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o stats-service .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/stats-service .

EXPOSE 8082

ENV SERVICE_NAME=stats-service
ENV SERVICE_PORT=8082
ENV MYSQL_HOST=mysql
ENV MYSQL_PORT=3306
ENV MYSQL_USER=root
ENV MYSQL_PASSWORD=password
ENV MYSQL_DATABASE=demo

CMD ["./stats-service"]
