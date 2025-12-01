# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o notes-app ./cmd/server

# Runtime stage
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/notes-app .

EXPOSE 8080

CMD ["./notes-app"]

