# ============================================
# Etapa 1: Builder - Compilación de la aplicación
# ============================================
FROM golang:1.24.1-alpine AS builder

# Instalar dependencias necesarias para la compilación
RUN apk add --no-cache git ca-certificates tzdata

# Establecer directorio de trabajo
WORKDIR /build

# Copiar archivos de dependencias primero (para aprovechar cache de Docker)
COPY go.mod go.sum ./
RUN go mod download

# Copiar el código fuente
COPY . .

# Compilar la aplicación con optimizaciones
# -ldflags="-s -w" reduce el tamaño del binario eliminando información de debug
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o medical_history_backend \
    main.go

# ============================================
# Etapa 2: Runtime - Imagen final mínima
# ============================================
FROM alpine:latest

# Instalar certificados CA y timezone data
RUN apk --no-cache add ca-certificates tzdata

# Crear usuario no-root para ejecutar la aplicación
RUN addgroup -g 1000 app-users && \
    adduser -D -u 1000 -G app-users app-user

# Establecer directorio de trabajo
WORKDIR /app

# Copiar el binario compilado desde la etapa builder
COPY --from=builder /build/medical_history_backend .

# Copiar el schema embebido (necesario para GraphQL)
COPY --from=builder /build/schema ./schema

# Crear directorios necesarios
RUN mkdir -p /app/etc /app/logs /var/tmp/medical_history && \
    chown -R app-user:app-users /app /var/tmp/medical_history

# Cambiar al usuario no-root
USER app-user

# Exponer el puerto (ajustar según tu configuración)
EXPOSE 8080 8443

# Healthcheck para verificar que la aplicación está funcionando
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# Comando por defecto
CMD ["./medical_history_backend"]
