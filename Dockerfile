# Build stage for the Go backend.
FROM golang:1.24-alpine AS backend-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -o /out/server ./cmd/server

# Build stage for the Vue frontend.
FROM node:20-alpine AS frontend-build
WORKDIR /web
COPY web/package.json web/package-lock.json* ./
RUN npm install
COPY web/ ./
RUN npm run build

# Runtime stage.
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend-build /out/server /app/server
COPY --from=frontend-build /web/dist /app/web/dist
COPY migrations /app/migrations
COPY api/openapi /app/api/openapi
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080 \
    LOG_LEVEL=info \
    LOG_FORMAT=json \
    LOG_OUTPUT=stderr \
    STORAGE_ROOT_DIR=/app/var/attachments
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s CMD wget -q -O- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/server"]
