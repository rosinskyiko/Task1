FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN go build -o app

FROM debian:bookworm-slim
WORKDIR /root/
COPY --from=builder /app/app .
EXPOSE 8080
CMD ["./app"]