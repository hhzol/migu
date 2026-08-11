# Build stage
FROM golang:1.22.12-alpine AS builder

# 预先在 builder 阶段安装证书和时区文件
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# 优先复制依赖定义文件，利用 Docker 缓存
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# -ldflags="-s -w": 去除符号表和调试信息
# -trimpath: 移除代码中的源码路径，缩小体积并提高安全性
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o migu-server .

# Runtime stage - 使用空白镜像 scratch
FROM scratch

# 从 builder 拷贝 SSL 证书（保证 HTTPS 请求正常）和时区文件（保证 TZ=Asia/Shanghai 生效）
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

WORKDIR /app

# 从 builder 复制二进制文件
COPY --from=builder /app/migu-server .

EXPOSE 6699

ENV mport=6699
ENV programInfoUpdateInterval=1
ENV TZ=Asia/Shanghai

CMD ["./migu-server"]