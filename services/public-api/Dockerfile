FROM golang:1.24-alpine as builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o public-api cmd/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/public-api .
CMD ["./public-api"]