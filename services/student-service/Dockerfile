# --- Build stage ---
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /student-service ./main.go

# --- Runtime stage ---
FROM alpine:3.20
WORKDIR /app
COPY --from=build /student-service /app/student-service
ENV PORT=8085
EXPOSE 8085
ENTRYPOINT ["/app/student-service"]
