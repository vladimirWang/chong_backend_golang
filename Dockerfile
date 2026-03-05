# 构建阶段
FROM golang:1.24-alpine AS builder

WORKDIR /app

# 国内环境使用 Go 模块代理，避免 proxy.golang.org 超时
ENV GOPROXY=https://goproxy.cn,direct

# 安装依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并构建
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /chong-backend .

# 运行阶段
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

# 从构建阶段复制二进制
COPY --from=builder /chong-backend .

# 创建上传目录
RUN mkdir -p uploads

EXPOSE 8888

CMD ["./chong-backend"]
