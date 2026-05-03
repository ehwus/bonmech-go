# Stage 1: Build frontend with Bun
FROM oven/bun:1 AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package.json frontend/bun.lockb ./
RUN bun install --frozen-lockfile
COPY frontend/ ./
RUN bun run build

# Stage 2: Build Go binary
FROM golang:1.23-alpine AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY server/ ./server/
COPY --from=frontend-builder /app/frontend/dist ./dist
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o bonmech-server .

# Stage 3: Minimal runtime image
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=go-builder /app/bonmech-server .
EXPOSE 8080
CMD ["./bonmech-server"]
