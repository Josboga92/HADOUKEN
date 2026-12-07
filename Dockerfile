# ==========================================
# AGENTE HADOKEN - Dockerfile para Render.com
# ==========================================

# Stage 1: Build Frontend (Angular)
FROM node:24-bookworm-slim AS frontend
WORKDIR /app/frontend

# Instalar dependencias
COPY frontend/package*.json ./
RUN npm install

# Copiar código fuente y compilar
COPY frontend/ ./
RUN npm run build

# ==========================================
# Stage 2: Build Backend (Go)
# ==========================================
FROM golang:1.27-alpine AS backend
WORKDIR /app/backend

# Instalar dependencias de Go
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copiar código fuente y compilar
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o servidor ./cmd/server/

# ==========================================
# Stage 3: Runtime (Alpine ligero)
# ==========================================
FROM alpine:3.22
WORKDIR /app

# Instalar certificados CA para HTTPS
RUN apk --no-cache add ca-certificates

# Copiar archivos estáticos del frontend compilado
COPY --from=frontend /app/frontend/dist/frontend/browser ./static/

# Copiar binario del backend
COPY --from=backend /app/backend/servidor ./servidor

# Copiar go.mod para referencia (opcional)
COPY --from=backend /app/backend/go.mod ./backend/go.mod

# Exponer puerto (Render inyecta PORT dinámicamente)
EXPOSE 10000

# Puerto por defecto (Render inyecta PORT en runtime)
ENV PORT=10000
# APP_BIND_ADDR se resuelve desde variables de entorno en el servidor Go

# Ejecutar el servidor
CMD ["./servidor"]