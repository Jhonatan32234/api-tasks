# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Instalar dependencias necesarias para compilar
RUN apk add --no-cache gcc musl-dev

# Copiar archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente
COPY . .

# Compilar la aplicación
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Production stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# Copiar el binario compilado
COPY --from=builder /app/main .
COPY --from=builder /app/.env.example .env

# Exponer puerto
EXPOSE 8080

# Ejecutar la aplicación
CMD ["./main"]