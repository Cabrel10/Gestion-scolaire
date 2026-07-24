# --- Build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /grade-service ./main.go

# --- Runtime stage ---
FROM alpine:3.20
WORKDIR /app
COPY --from=build /grade-service /app/grade-service
ENV PORT=8086
EXPOSE 8086
ENTRYPOINT ["/app/grade-service"]
