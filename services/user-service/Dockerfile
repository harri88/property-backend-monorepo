FROM golang:1.24-alpine as builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o user-service cmd/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/user-service .
CMD ["./user-service"]