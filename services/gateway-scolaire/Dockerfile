# --- Build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /gateway ./main.go

# --- Runtime stage ---
FROM alpine:3.20
WORKDIR /app
COPY --from=build /gateway /app/gateway
COPY static /app/static
ENV PORT=8081 STATIC_DIR=/app/static
EXPOSE 8081
ENTRYPOINT ["/app/gateway"]
