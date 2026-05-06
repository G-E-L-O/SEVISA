# Etapa 1: Compilación y Generación de Proto
FROM golang:1.23-alpine AS builder

# Instalar dependencias necesarias para protoc
RUN apk add --no-cache protobuf protobuf-dev git

# Usar el proxy oficial de Go para evitar problemas de red
ENV GOPROXY=https://proxy.golang.org,direct

# Instalar plugins de Go para protoc de forma individual para mejor caché
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

WORKDIR /app

# Copiar archivos de dependencias
COPY go.mod ./
RUN go mod download

# Copiar el resto del código
COPY . .
RUN go mod tidy

# Generar código gRPC
RUN protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/sevisa.proto

# Argumento para saber qué servicio compilar
ARG SERVICE_NAME
RUN go build -o sevisa-service services/${SERVICE_NAME}/main.go

# Etapa 2: Imagen final ligera
FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /root/
COPY --from=builder /app/sevisa-service .

# El puerto dependerá del servicio, pero lo manejamos en el compose
CMD ["./sevisa-service"]
