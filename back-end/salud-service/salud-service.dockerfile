# Etapa de compilación
FROM golang:1.23 AS builder

WORKDIR /app

# Copiar dependencias primero (go.mod y go.sum están en la raíz de tu repo)
COPY go.mod go.sum ./
RUN go mod download

# Copiar todo el código (cmd/, salud-service/, etc.)
COPY . .

# Compilar binario
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd/api

# Etapa final (imagen ligera)
FROM debian:bullseye-slim

WORKDIR /app

# Instalar dependencias mínimas
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

# Copiar binario desde la etapa anterior
COPY --from=builder /app/main .

# Exponer puerto
EXPOSE 8080

# Comando por defecto
CMD ["./main"]


