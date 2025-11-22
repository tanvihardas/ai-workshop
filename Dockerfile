# Multi-stage build for Go backend
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app

COPY backend/go.mod backend/go.sum ./backend/
WORKDIR /app/backend
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Frontend build
FROM node:18-alpine AS frontend-builder

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .
RUN npm run build

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy backend binary
COPY --from=backend-builder /app/backend/main ./backend/main

# Copy frontend build
COPY --from=frontend-builder /app/dist ./frontend/dist

EXPOSE 8080

ENV ENV=production

WORKDIR /app/backend
CMD ["./main"]

