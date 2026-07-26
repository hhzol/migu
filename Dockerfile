# Build stage
FROM golang:1.22.12-alpine AS builder

WORKDIR /app

COPY go.mod .
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o migu-server .

# Runtime stage - using scratch to keep image minimal
FROM scratch

WORKDIR /app

# Copy ca-certificates from builder for HTTPS
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary from builder
COPY --from=builder /app/migu-server .

EXPOSE 6699

ENV mport=6699
ENV programInfoUpdateInterval=1

CMD ["./migu-server"]
