# --- Build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /teacher-service ./cmd

# --- Runtime stage ---
FROM alpine:3.20
WORKDIR /app
COPY --from=build /teacher-service /app/teacher-service
ENV PORT=8087
EXPOSE 8087
ENTRYPOINT ["/app/teacher-service"]
