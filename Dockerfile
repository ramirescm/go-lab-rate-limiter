# Stage 1: Build
FROM golang:1.24.5-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o ratelimiter main.go

# Stage 2: Final
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/ratelimiter .
ENTRYPOINT ["./ratelimiter"]
