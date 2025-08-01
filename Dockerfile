FROM golang:1.24.3 as builder

WORKDIR /app

COPY proto proto
COPY .env .env

COPY gateway/go.mod gateway/go.sum ./gateway/
COPY gateway/ ./gateway/

RUN cd gateway && \
    go mod download && \
    CGO_ENABLED=0 GOOS=linux go build -o gateway

FROM alpine:latest
WORKDIR /app

RUN apk add --no-cache curl

COPY --from=builder /app/gateway/gateway .

EXPOSE 8080  
CMD ["./gateway"]