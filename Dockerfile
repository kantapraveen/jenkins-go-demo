
# Stage 1: Build the Go application
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Create a lightweight runtime image
FROM alpine:3.21

WORKDIR /app

RUN adduser -D appuser

COPY --from=builder /app/server .

USER appuser

EXPOSE 8080

CMD ["./server"]
