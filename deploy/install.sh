#!/usr/bin/env bash
# 绫音交流论坛 一键部署（Linux / Debian / Ubuntu）
#
#   sudo ./install.sh                    # 全新服务器：缺什么自动装什么
#   sudo ./install.sh --dsn 'user:pass@tcp(127.0.0.1:3306)/forum?...'
#   sudo ./install.sh --no-deps          # 不自动安装，只检查
#   sudo ./install.sh --dry-run          # 只打印计划
set -euo pipefail

APP_NAME="ayane-forum"
APP_DIR="/opt/ayane-forum"
DATA_DIR="/var/lib/ayane-forum"
CONF_DIR="/etc/ayane-forum"
CONF_FILE="$CONF_DIR/config.yaml"
SERVICE_FILE="/etc/systemd/system/${APP_NAME}.service"
SERVICE_USER="ayane"
PORT=1171

AUTO_DEPS=1
DRY_RUN=0
DSN=""
REDIS_ADDR=""
ADMIN_PASSWORD=""

usage() {
  cat <<'EOF'
用法: sudo ./install.sh [选项]

  --no-deps              不自动安装依赖，只检查 MySQL/Redis/curl
  --with-deps            兼容旧参数（默认就是自动安装）
  --dsn DSN              直接使用已有 MySQL 的 DSN（同时跳过建库）
  --redis ADDR           Redis 地址，默认 127.0.0.1:6379
  --admin-password PWD   首次安装的管理员密码（默认随机生成）
  --dry-run              只打印计划，不改系统
  -h, --help             帮助
EOF
}

die() { echo "错误: $*" >&2; exit 1; }
run() {
  if [ "$DRY_RUN" = "1" ]; then echo "[dry-run] $*"; else "$@"; fi
}
rand_hex() { head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'; }
check_tcp() { (exec 3<>"/dev/tcp/$1/$2") >/dev/null 2>&1; }

while [ $# -gt 0 ]; do
  case "$1" in
    --with-deps)      AUTO_DEPS=1; shift ;;
    --no-deps)        AUTO_DEPS=0; shift ;;
    --dsn)            DSN="${2:?--dsn needs a value}"; shift 2 ;;
    --redis)          REDIS_ADDR="${2:?--redis needs a value}"; shift 2 ;;
    --admin-password) ADMIN_PASSWORD="${2:?--admin-password needs a value}"; shift 2 ;;
    --dry-run)        DRY_RUN=1; shift ;;
    -h|--help)        usage; exit 0 ;;
    *) echo "未知参数: $1" >&2; usage; exit 2 ;;
  esac
done

SRC_DIR="$(cd "$(dirname "$0")" && pwd)"
SRC_BIN="$SRC_DIR/ayane-forum"
SRC_WEB="$SRC_DIR/web"
SRC_UNIT="$SRC_DIR/ayane-forum.service"

NEW_INSTALL=1
[ -f "$CONF_FILE" ] && NEW_INSTALL=0
REDIS_ADDR="${REDIS_ADDR:-127.0.0.1:6379}"
REDIS_HOST="${REDIS_ADDR%:*}"
REDIS_PORT="${REDIS_ADDR##*:}"

if [ "$DRY_RUN" = "1" ]; then
  cat <<EOF
[dry-run] 绫音交流论坛 安装计划
  架构:       $(uname -m)
  安装目录:   $APP_DIR
  数据目录:   $DATA_DIR
  配置文件:   $CONF_FILE
  服务单元:   $SERVICE_FILE（监听 0.0.0.0:$PORT）
  安装类型:   $([ "$NEW_INSTALL" = "1" ] && echo "全新安装" || echo "升级（保留配置/数据）")
  依赖:       $([ "$AUTO_DEPS" = "1" ] && echo "缺失时自动安装 MySQL/Redis/curl" || echo "不自动安装，仅检查")
  DSN:        $([ -n "$DSN" ] && echo "使用传入的 --dsn" || echo "未传，将尝试本机 MySQL root 初始化")
  包文件:     binary=$([ -f "$SRC_BIN" ] && echo yes || echo no) web=$([ -d "$SRC_WEB/dist" ] && echo yes || echo no) unit=$([ -f "$SRC_UNIT" ] && echo yes || echo no)
EOF
  exit 0
fi

[ -f "$SRC_BIN" ] || die "安装包缺少 ayane-forum 二进制"
[ -d "$SRC_WEB/dist" ] || die "安装包缺少 web/dist"
[ -f "$SRC_UNIT" ] || die "安装包缺少 ayane-forum.service"

[ "$(id -u)" = "0" ] || die "请用 root / sudo 运行"
command -v systemctl >/dev/null 2>&1 || die "需要 systemd"

PKG_MANAGER=""
if command -v apt-get >/dev/null 2>&1; then
  PKG_MANAGER=apt
elif command -v dnf >/dev/null 2>&1; then
  PKG_MANAGER=dnf
elif command -v yum >/dev/null 2>&1; then
  PKG_MANAGER=yum
fi

install_pkgs() {
  case "$PKG_MANAGER" in
    apt)
      apt-get update -qq
      DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "$@"
      ;;
    dnf) dnf install -y "$@" ;;
    yum) yum install -y "$@" ;;
    *) die "未识别的包管理器；请手动安装：$*" ;;
  esac
}

start_mysql() {
  systemctl enable --now mysql 2>/dev/null || systemctl enable --now mariadb 2>/dev/null || systemctl enable --now mysqld 2>/dev/null || true
}
start_redis() {
  systemctl enable --now redis-server 2>/dev/null || systemctl enable --now redis 2>/dev/null || true
}
wait_tcp() {
  local host=$1 port=$2
  for _ in $(seq 1 60); do
    check_tcp "$host" "$port" && return 0
    sleep 1
  done
  return 1
}

pkg_installed() {
  case "$PKG_MANAGER" in
    apt) dpkg -s "$1" >/dev/null 2>&1 ;;
    dnf|yum) rpm -q "$1" >/dev/null 2>&1 ;;
    *) return 1 ;;
  esac
}
reinstall_pkgs() {
  case "$PKG_MANAGER" in
    apt)
      apt-get update -qq
      DEBIAN_FRONTEND=noninteractive apt-get install --reinstall -y -qq "$@"
      ;;
    dnf) dnf reinstall -y "$@" ;;
    yum) yum reinstall -y "$@" ;;
    *) die "未识别的包管理器；无法重装：$*" ;;
  esac
}
service_exists() { systemctl cat "$1" >/dev/null 2>&1; }
mysql_installed() {
  pkg_installed mysql-server || pkg_installed mariadb-server || command -v mysqld >/dev/null 2>&1
}
redis_installed() {
  pkg_installed redis-server || pkg_installed redis || command -v redis-server >/dev/null 2>&1
}
mysql_service_exists() {
  service_exists mysql.service || service_exists mariadb.service || service_exists mysqld.service
}
redis_service_exists() {
  service_exists redis-server.service || service_exists redis.service
}
install_mysql_pkgs() {
  case "$PKG_MANAGER" in
    apt|dnf|yum) install_pkgs mysql-server curl ca-certificates ;;
    *) die "无法自动安装 MySQL：未识别包管理器" ;;
  esac
}
install_redis_pkgs() {
  case "$PKG_MANAGER" in
    apt) install_pkgs redis-server redis-tools curl ca-certificates ;;
    dnf|yum) install_pkgs redis curl ca-certificates ;;
    *) die "无法自动安装 Redis：未识别包管理器" ;;
  esac
}
install_mysql_client() {
  case "$PKG_MANAGER" in
    apt) install_pkgs mysql-client 2>/dev/null || install_pkgs default-mysql-client ;;
    dnf|yum) install_pkgs mysql ;;
    *) die "请手动安装 mysql 客户端" ;;
  esac
}

ensure_redis() {
  echo "==> 检查 Redis ($REDIS_ADDR)"
  if check_tcp "$REDIS_HOST" "$REDIS_PORT"; then
    echo "    Redis 已运行"
    return
  fi
  [ "$AUTO_DEPS" = "1" ] || die "Redis 不可达：$REDIS_ADDR；请先启动，或去掉 --no-deps。"
  case "$REDIS_HOST" in
    127.0.0.1|localhost) ;;
    *) die "外部 Redis 不可达：$REDIS_ADDR，无法在本机自动安装。" ;;
  esac

  if redis_installed; then
    if redis_service_exists; then
      echo "    Redis 已安装但未运行，启动服务"
    else
      echo "    Redis 已安装但服务单元不存在，重新安装..."
      if pkg_installed redis-server; then reinstall_pkgs redis-server; else reinstall_pkgs redis; fi
      systemctl daemon-reload
    fi
  else
    echo "    Redis 未安装，自动下载安装..."
    install_redis_pkgs
  fi
  start_redis
  wait_tcp "$REDIS_HOST" "$REDIS_PORT" || die "Redis 启动后仍不可达：$REDIS_ADDR"
  echo "    Redis 已启动"
}

ensure_mysql() {
  echo "==> 检查 MySQL"
  if ! check_tcp 127.0.0.1 3306; then
    [ "$AUTO_DEPS" = "1" ] || die "MySQL 未运行；请先启动，或去掉 --no-deps。"
    if mysql_installed; then
      if mysql_service_exists; then
        echo "    MySQL 已安装但未运行，启动服务"
      else
        echo "    MySQL 已安装但服务单元不存在，重新安装..."
        if pkg_installed mysql-server; then reinstall_pkgs mysql-server; else reinstall_pkgs mariadb-server; fi
        systemctl daemon-reload
      fi
    else
      echo "    MySQL 未安装，自动下载安装..."
      install_mysql_pkgs
    fi
    start_mysql
    wait_tcp 127.0.0.1 3306 || die "MySQL 启动后仍不可达"
  fi
  if ! command -v mysql >/dev/null 2>&1; then
    [ "$AUTO_DEPS" = "1" ] || die "未找到 mysql 客户端"
    install_mysql_client
  fi
  if ! command -v mysqldump >/dev/null 2>&1 && [ "$AUTO_DEPS" = "1" ]; then
    install_mysql_client
  fi
  mysql -uroot -e 'SELECT 1' >/dev/null 2>&1 || die "无法用 root 连接本机 MySQL；请准备数据库并传 --dsn。"
  echo "    MySQL 已就绪"
}

ensure_mysqldump() {
  if command -v mysqldump >/dev/null 2>&1; then return 0; fi
  if [ "$AUTO_DEPS" = "1" ] && [ -n "$PKG_MANAGER" ]; then
    echo "==> 安装 mysql 客户端（后台备份需要 mysqldump）"
    install_mysql_client
  else
    echo "警告: 未找到 mysqldump，管理员后台的数据库备份将不可用；请安装 mysql-client。"
  fi
}

ensure_redis
if [ "$NEW_INSTALL" = "0" ] || [ -n "$DSN" ]; then
  ensure_mysqldump
fi

echo "==> 创建系统用户与目录"
if ! getent group "$SERVICE_USER" >/dev/null 2>&1 && ! grep -q "^$SERVICE_USER:" /etc/group 2>/dev/null; then
  groupadd --system "$SERVICE_USER"
fi
if ! id -u "$SERVICE_USER" >/dev/null 2>&1; then
  useradd --system --gid "$SERVICE_USER" --home "$DATA_DIR" --shell "$(command -v nologin || echo /bin/false)" "$SERVICE_USER"
fi
install -d -m 0755 "$APP_DIR" "$CONF_DIR"
install -d -m 0750 -o "$SERVICE_USER" -g "$SERVICE_USER" "$DATA_DIR" "$DATA_DIR/logs" "$DATA_DIR/uploads" "$DATA_DIR/backups"

if [ "$NEW_INSTALL" = "1" ]; then
  if [ -z "$DSN" ]; then
    ensure_mysql

    DB_PASS="$(rand_hex 8)"
    mysql -uroot <<SQL
CREATE DATABASE IF NOT EXISTS forum CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'forum'@'localhost' IDENTIFIED BY '${DB_PASS}';
ALTER USER 'forum'@'localhost' IDENTIFIED BY '${DB_PASS}';
GRANT ALL PRIVILEGES ON forum.* TO 'forum'@'localhost';
CREATE USER IF NOT EXISTS 'forum'@'127.0.0.1' IDENTIFIED BY '${DB_PASS}';
ALTER USER 'forum'@'127.0.0.1' IDENTIFIED BY '${DB_PASS}';
GRANT ALL PRIVILEGES ON forum.* TO 'forum'@'127.0.0.1';
FLUSH PRIVILEGES;
SQL
    DSN="forum:${DB_PASS}@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=True&loc=Local"
    echo "==> 已创建数据库 forum 与用户 forum"
  fi

  JWT_SECRET="$(rand_hex 16)"
  [ -n "$ADMIN_PASSWORD" ] || ADMIN_PASSWORD="$(rand_hex 6)"

  echo "==> 生成配置 $CONF_FILE"
  install -d -m 0755 "$CONF_DIR"
  TMP_CONF="$(mktemp)"
  cat > "$TMP_CONF" <<EOF
server:
  port: $PORT

web:
  dir: "$APP_DIR/web/dist"

mysql:
  dsn: "$DSN"
  max_open_conns: 50
  max_idle_conns: 10

redis:
  addr: "$REDIS_ADDR"
  db: 0
  password: ""

jwt:
  secret: "$JWT_SECRET"
  access_ttl: "24h"
  issuer: "forum"

admin:
  username: "admin"
  password: "$ADMIN_PASSWORD"

smtp:
  host: ""
  port: 465
  username: ""
  password: ""
  from: ""

log:
  level: "info"
  dir: "$DATA_DIR/logs"
  max_size_mb: 100
  max_backups: 7
  max_age_days: 30

upload:
  dir: "$DATA_DIR/uploads"
  max_size: 5242880

backup:
  dir: "$DATA_DIR/backups"
  interval_hours: 6
  keep: 28
EOF
  chown root:"$SERVICE_USER" "$TMP_CONF" 2>/dev/null || true
  install -m 0640 -o root -g "$SERVICE_USER" "$TMP_CONF" "$CONF_FILE"
  rm -f "$TMP_CONF"
else
  echo "==> 检测到现有配置，保留 $CONF_FILE（升级，不重置管理员密码）"
  chown root:"$SERVICE_USER" "$CONF_FILE" 2>/dev/null || true
  chmod 0640 "$CONF_FILE"
  if ! grep -q '^backup:' "$CONF_FILE"; then
    cat >> "$CONF_FILE" <<EOF

backup:
  dir: "$DATA_DIR/backups"
  interval_hours: 6
  keep: 28
EOF
    echo "==> 已在现有配置中补充数据库备份设置"
  fi
fi

if systemctl is-active --quiet "$APP_NAME" 2>/dev/null; then
  echo "==> 停止现有服务"
  systemctl stop "$APP_NAME"
fi

echo "==> 安装二进制与前端"
install -m 0755 "$SRC_BIN" "$APP_DIR/ayane-forum"
rm -rf "$APP_DIR/web"
cp -a "$SRC_WEB" "$APP_DIR/web"
chown -R root:root "$APP_DIR/web"

echo "==> 安装 systemd 单元"
install -m 0644 "$SRC_UNIT" "$SERVICE_FILE"
systemctl daemon-reload
systemctl enable "$APP_NAME" >/dev/null
systemctl restart "$APP_NAME"

echo "==> 健康检查"
HEALTH_OK=0
if command -v curl >/dev/null 2>&1; then
  for _ in $(seq 1 60); do
    if curl -fsS "http://127.0.0.1:$PORT/health" >/dev/null 2>&1; then
      HEALTH_OK=1
      break
    fi
    sleep 1
  done
  if [ "$HEALTH_OK" != "1" ]; then
    echo "健康检查失败，最近日志：" >&2
    journalctl -u "$APP_NAME" -n 50 --no-pager 2>/dev/null | tail -50 >&2 || true
    exit 1
  fi
else
  echo "未找到 curl，跳过健康检查；请手动执行 curl http://127.0.0.1:$PORT/health"
fi

echo
echo "================ 绫音交流论坛 ================"
echo "访问地址: http://<服务器IP>:$PORT"
echo "管理账号: admin"
if [ "$NEW_INSTALL" = "1" ]; then
  echo "管理员密码: $ADMIN_PASSWORD"
else
  echo "管理员密码: 沿用现有配置（未修改）"
fi
echo "配置文件: $CONF_FILE"
echo "数据目录: $DATA_DIR"
echo "服务状态: systemctl status $APP_NAME"
echo "实时日志: journalctl -u $APP_NAME -f"
if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  echo "防火墙提示: ufw allow $PORT/tcp"
fi
echo "==============================================="
