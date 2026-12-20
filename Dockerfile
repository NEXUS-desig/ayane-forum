# ---------- 前端构建 ----------
FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --allow-remote=all --no-audit --no-fund || npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# ---------- 后端构建 ----------
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git
WORKDIR /build
COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /ayane-forum ./cmd/forum

# ---------- 运行 ----------
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /ayane-forum ./ayane-forum
COPY --from=web /web/dist ./web/dist

EXPOSE 10086
ENTRYPOINT ["./ayane-forum"]
