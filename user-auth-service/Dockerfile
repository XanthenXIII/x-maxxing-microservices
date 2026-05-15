FROM golang:1.21-alpine AS builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY . .
RUN go mod tidy && CGO_ENABLED=1 GOOS=linux go build -a -ldflags="-linkmode external -extldflags '-static'" -o service .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/service .
RUN mkdir -p /data
ENV PORT=3001
EXPOSE 3001
CMD ["./service"]
