# =========================
# 1. BUILD STAGE
# =========================
FROM golang:1.22-alpine AS builder

WORKDIR /app

# bağımlılıkları kopyala
COPY go.mod go.sum ./
RUN go mod download

# source code
COPY . .

# binary build (küçük & statik)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app

# =========================
# 2. RUNTIME STAGE
# =========================
FROM alpine:latest

WORKDIR /root/

# sadece binary kopyala
COPY --from=builder /app/app .

# port
EXPOSE 8080

# run
CMD ["./app"]