# ---------- 构建阶段 ----------
FROM golang:1.24-alpine AS builder

# 安装 git（go mod 需要）
RUN apk add --no-cache git

WORKDIR /build

# 先拷贝依赖文件，利用 Docker 缓存层
COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download

# 拷贝源码
COPY . .

# 编译（CGO 禁用，静态链接）
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /forum ./cmd/forum

# ---------- 运行阶段 ----------
FROM alpine:3.20

# 安装 ca-certificates（HTTPS 需要）和 tzdata（时区）
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# 从构建阶段拷贝二进制
COPY --from=builder /forum .

# 配置文件通过 volume 挂载或环境变量 FORUM_CONFIG 指定
EXPOSE 8080

ENTRYPOINT ["./forum"]
