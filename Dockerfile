# Build stage
FROM golang:1.22.12-alpine AS builder

WORKDIR /app

COPY go.mod .
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o migu-server .

# Runtime stage - use alpine for timezone support
FROM alpine:latest

WORKDIR /app

# Install ca-certificates and timezone data
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/migu-server .

# Create files directory
RUN mkdir -p files

EXPOSE 6699

ENV mport=6699
ENV programInfoUpdateInterval=1
ENV TZ=Asia/Shanghai

CMD ["./migu-server"]
EOF
