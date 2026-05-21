# stage 1: build Golang binary
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .

# download deps
RUN go mod tidy

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# stage 2: run the binary
FROM alpine:latest
WORKDIR /app

# directory where SQLite lives
RUN mkdir /app/data
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]

