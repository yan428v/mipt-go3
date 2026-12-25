FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /bin/auth ./cmd/auth

FROM alpine:3.24
WORKDIR /app
COPY --from=builder /bin/auth ./auth
EXPOSE 50051
CMD ["./auth"]
