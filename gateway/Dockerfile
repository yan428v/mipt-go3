FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /bin/gateway ./cmd/gateway

FROM alpine:3.24
WORKDIR /app
COPY --from=builder /bin/gateway ./gateway
EXPOSE 8080
CMD ["./gateway"]
