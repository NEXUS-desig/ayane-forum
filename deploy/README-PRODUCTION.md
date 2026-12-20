# 绫音交流论坛 — 生产部署说明

单 Go 进程同时提供 API 和前端静态页面，监听 `0.0.0.0:1171`；不需要 Nginx 也能直接访问。
MySQL / Redis 是必需依赖。

## 1. 全新 Ubuntu / Debian 服务器

```bash
# 包内没有顶层目录：解压到空目录后直接运行 install.sh
mkdir -p /tmp/ayane-forum-install
cd /tmp/ayane-forum-install
tar xzf /path/to/ayane-forum-linux-amd64.tar.gz
sudo bash install.sh
```

脚本会**自动检测并安装缺失的依赖**（MySQL、Redis、curl、ca-certificates），然后：

1. 启动 MySQL / Redis；
2. 创建数据库 `forum` 和用户 `forum`（随机密码，localhost + 127.0.0.1）；
3. 生成 `/etc/ayane-forum/config.yaml`（随机 JWT secret、随机管理员密码）；
4. 安装到 `/opt/ayane-forum`，数据放 `/var/lib/ayane-forum`；
5. 安装并启动 `ayane-forum.service`，检查 `/health`。

不想让脚本安装依赖时加 `--no-deps`（只检查，缺了会报错退出）。
`--with-deps` 仍可传，但现在默认就是自动安装。

安装结束会打印：

```
访问地址: http://<服务器IP>:1171
管理账号: admin
管理员密码: <只打印一次>
```

如果服务器有防火墙/安全组，放行 1171 端口：

```bash
ufw allow 1171/tcp
```

程序监听所有网卡，不限制访问域名/IP。

## 2. 已有 MySQL / Redis

先准备数据库（库名、用户、授权自定），然后：

```bash
sudo bash install.sh \
  --dsn 'forum:你的密码@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=True&loc=Local' \
  --redis '127.0.0.1:6379'
```

已有数据库里如果已经有 `admin` 用户，配置里的管理员密码不会覆盖它。

## 3. 升级

上传新部署包并解压，执行（脚本只补缺失依赖，不会重装已有服务）：

```bash
sudo bash install.sh
```

会保留 `/etc/ayane-forum/config.yaml`、数据库和上传文件，只替换二进制/前端并重启服务。

## 4. 配置

- 配置文件：`/etc/ayane-forum/config.yaml`（`root:ayane 0640`）
- 修改 SMTP（邮箱验证码注册）后：`systemctl restart ayane-forum`
- `smtp.host` 为空时邮件功能关闭，其余功能不受影响
- 上传大小：`upload.max_size`（默认 5MB）
- 日志：`journalctl -u ayane-forum -f` 或 `/var/lib/ayane-forum/logs/`
- 上传文件：`/var/lib/ayane-forum/uploads/`

## 4.1 数据库备份

- 服务启动先备份一次，之后按 `backup.interval_hours`（默认 6 小时）自动备份；
- 备份目录 `/var/lib/ayane-forum/backups`，保留最近 `backup.keep` 份（默认 28）；
- 管理员后台「数据备份」页签：立即备份、查看大小/时间、下载 `.sql.gz`；
- 依赖 `mysqldump`：安装脚本检测缺失会自动安装 `mysql-client`；
- 备份失败看 `journalctl -u ayane-forum`（常见原因：mysqldump 缺失、数据库账号权限不足）。

## 5. 反向代理 / HTTPS（可选）

项目自带静态服务，一般直接 `http://IP:1171` 即可。需要域名和 HTTPS 时，
参考 `nginx.conf.example` 用 Nginx 反代到 `127.0.0.1:1171`，再用 certbot 申请证书。

## 6. 备份 / 恢复

```bash
# 数据库
mysqldump -uroot forum > forum-$(date +%F).sql
# 上传文件 + 配置
tar czf ayane-files-$(date +%F).tar.gz /var/lib/ayane-forum /etc/ayane-forum
```

恢复：停服务 → 导入 SQL → 解压数据/配置 → 启动。

## 7. 排障

```bash
systemctl status ayane-forum
journalctl -u ayane-forum -n 100 --no-pager
curl -s http://127.0.0.1:1171/health
ss -lntp | grep 1171
```

- 健康检查失败：先看 MySQL / Redis 是否运行、DSN 是否正确。
- 端口不通：检查 ufw / 云安全组 / 1171 监听。
- Redis 是必需依赖；Redis 不可用时进程无法启动。

## 8. 注意

- 部署包不含任何真实 SMTP 密码、JWT secret 或数据库密码。
- 首次安装的管理员密码只打印一次；请立即保存。
- 当前版本没有内置「忘记管理员密码」命令；如忘记，可在备份后通过数据库处理，
  或重新部署到新库。
