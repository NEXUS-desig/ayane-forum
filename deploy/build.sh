#!/usr/bin/env bash
# 在开发机构建「部署包」与「源码包」。
# 依赖：Go 1.26+、Node 18+、npm、tar、sha256sum。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"
mkdir -p "$DIST"

export GOFLAGS="${GOFLAGS:--buildvcs=false}"
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
command -v go >/dev/null 2>&1 || { echo "缺少 go，请把 Go 加入 PATH"; exit 1; }
command -v npm >/dev/null 2>&1 || { echo "缺少 npm"; exit 1; }

# Windows Git Bash 下 GNU tar 调 gzip 可能失败，优先用系统 bsdtar。
TAR_CMD=tar
if [ -x /c/Windows/System32/tar.exe ]; then TAR_CMD=/c/Windows/System32/tar.exe; fi

make_tar() { # make_tar OUT DIR —— 打包 DIR 的内容，不在包里套顶层目录
  local out=$1 dir=$2 tmp_dir tmp_out
  tmp_dir="$(mktemp -d)"
  tmp_out="$tmp_dir/pkg.tar.gz"
  if command -v cygpath >/dev/null 2>&1; then tmp_out="$(cygpath -m "$tmp_out")"; fi
  ( cd "$dir" && "$TAR_CMD" czf "$tmp_out" . )
  cp "$tmp_out" "$out"
  rm -rf "$tmp_dir"
}

echo "==> 构建前端（临时干净目录，避免本地 node_modules 文件锁）"
WEB_SRC="$ROOT/web"
WEB_BUILD="$(mktemp -d)"
cp "$WEB_SRC/package.json" "$WEB_SRC/package-lock.json" "$WEB_SRC/index.html" "$WEB_SRC/vite.config.ts" "$WEB_BUILD/"
cp "$WEB_SRC"/tsconfig*.json "$WEB_BUILD/" 2>/dev/null || true
cp -a "$WEB_SRC/src" "$WEB_SRC/public" "$WEB_BUILD/"
[ -f "$WEB_SRC/.oxlintrc.json" ] && cp "$WEB_SRC/.oxlintrc.json" "$WEB_BUILD/"
[ -f "$WEB_SRC/README.md" ] && cp "$WEB_SRC/README.md" "$WEB_BUILD/"
for envfile in "$WEB_SRC"/.env*; do [ -f "$envfile" ] && cp "$envfile" "$WEB_BUILD/"; done
( cd "$WEB_BUILD" && npm ci --allow-remote=all --no-audit --no-fund && npm run build )
rm -rf "$ROOT/web/dist"
cp -a "$WEB_BUILD/dist" "$ROOT/web/dist"
rm -rf "$WEB_BUILD"

echo "==> 构建 Linux 二进制"
for arch in amd64 arm64; do
  echo "  linux/$arch"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -buildvcs=false -trimpath -ldflags="-s -w" \
    -o "$DIST/ayane-forum-linux-$arch" ./cmd/forum
done

echo "==> 打部署包"
for arch in amd64 arm64; do
  # 每次都新建系统临时目录，避免旧 staging 被外部进程占用导致 rm 失败
  stage_root="$(mktemp -d)"
  stage="$stage_root/ayane-forum"
  mkdir -p "$stage/web"
  cp "$DIST/ayane-forum-linux-$arch" "$stage/ayane-forum"
  chmod +x "$stage/ayane-forum"
  cp -a web/dist "$stage/web/dist"
  cp deploy/config.example.yaml deploy/install.sh deploy/ayane-forum.service \
     deploy/nginx.conf.example deploy/README-PRODUCTION.md "$stage/"
  chmod +x "$stage/install.sh"
  make_tar "$DIST/ayane-forum-linux-$arch.tar.gz" "$stage"
  ( cd "$DIST" && sha256sum "ayane-forum-linux-$arch.tar.gz" > "ayane-forum-linux-$arch.tar.gz.sha256" )
  rm -rf "$stage_root" || true
  echo "  dist/ayane-forum-linux-$arch.tar.gz"
done

echo "==> 打源码包"
SRC_DATE="$(date +%Y-%m-%d)"
src_root="$(mktemp -d)"
src="$src_root/ayane-forum"
mkdir -p "$src/web" "$src/docs"
cp -a cmd internal pkg "$src/"
cp -a web/src web/public web/package.json web/package-lock.json web/index.html web/vite.config.ts "$src/web/"
cp web/tsconfig.app.json web/tsconfig.json web/tsconfig.node.json "$src/web/" 2>/dev/null || true
cp web/.gitignore web/.oxlintrc.json web/README.md "$src/web/" 2>/dev/null || true
cp docs/API接口文档.md docs/数据库设计.md docs/架构设计.md docs/部署指南.md docs/生产验收.md docs/invariants.md "$src/docs/" 2>/dev/null || true
cp -a deploy "$src/"
cp go.mod go.sum README.md Dockerfile docker-compose.yml config.yaml.example .gitignore .dockerignore "$src/"
make_tar "$DIST/ayane-forum-src-$SRC_DATE.tar.gz" "$src"
rm -rf "$src_root" || true
echo "  dist/ayane-forum-src-$SRC_DATE.tar.gz"

echo "==> 校验和"
( cd "$DIST" && sha256sum ayane-forum-linux-*.tar.gz "ayane-forum-src-$SRC_DATE.tar.gz" > SHA256SUMS )
ls -lh "$DIST"/ayane-forum-linux-*.tar.gz "$DIST"/ayane-forum-src-*.tar.gz "$DIST"/SHA256SUMS
