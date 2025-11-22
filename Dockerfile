# ======================
# 1. Build Go Backend
# ======================
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app/backend

# Copy go.mod and go.sum first for caching
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy the backend source code
COPY backend/ ./

# Build the backend binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main .


# ======================
# 2. Build Frontend
# ======================
FROM node:18-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy package.json + lock file
COPY package*.json ./

RUN npm install

# Copy the rest of the frontend source
COPY . . 

# Build the frontend
RUN npm run build


# ======================
# 3. Final Production Image
# ======================
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy backend binary
COPY --from=backend-builder /app/backend/main ./main

# Copy frontend build output
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist

EXPOSE 8080

ENV ENV=production

CMD ["./main"]
