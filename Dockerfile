# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o vidcrypt ./cmd/server

# Final stage
FROM alpine:3.20

# Install FFmpeg
RUN apk add --no-cache ffmpeg

WORKDIR /app

COPY --from=builder /app/vidcrypt .
COPY config/config.yaml config/config.yaml

# Directories for uploads and outputs
RUN mkdir -p uploads outputs

EXPOSE 8080

CMD ["./vidcrypt"]
