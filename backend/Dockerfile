# --- build stage ---
FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/server ./cmd/server

# --- runtime stage ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/server /app/server
# Render sets $PORT at runtime; the app reads it via internal/config, so no port is hardcoded here.
EXPOSE 8080
ENTRYPOINT ["/app/server"]
