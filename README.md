# 绫音交流论坛

一个面向玩家社区的交流论坛，基于 **Go + React** 全栈实现。支持版块帖子、楼中楼评论、点赞收藏订阅、实时通知、单聊私信、群聊、审计日志、邮箱验证码注册等功能。前端采用「学园终端」视觉语言：冰蓝纸面 / 深海藏青、天空蓝信号色与少量光环黄，支持浅色 / 深色主题，适配桌面与手机。

## 功能概览

- **账号系统**：用户名注册 / 邮箱验证码注册 / 图形验证码 / JWT 登录 / JWT 黑名单登出 / 三级角色（用户 / 版主 / 管理员）
- **个人资料**：昵称与签名、头像上传（自动裁剪 256×256）、历史头像切换、修改密码
- **内容**：版块、帖子（加精 / 锁定）、楼中楼评论（按楼层排序，`SELECT FOR UPDATE` 锁防并发）
- **互动**：点赞（帖 / 评论）、收藏、订阅（版块 / 帖子），全部幂等（`ON CONFLICT DO NOTHING`）
- **通知**：评论提醒、点赞提醒，未读数计数，定时清理 90 天已读通知
- **私信**：单聊会话（双向规范化）、未读数、在线心跳（30s）
- **群聊**：建群 / 解散 / 加成员 / 踢成员 / 群消息、入群未读初始化、已读位置记录
- **审计**：删帖 / 删评论 / 改角色 / 解散群 / 踢成员 / 版块 CRUD，异步写入（channel 缓冲 1024，满则丢弃不阻塞主业务）
- **运维**：健康检查、请求日志、慢请求 WARN、滚动文件日志、优雅关闭
- **数据库备份**：管理员后台「数据备份」页签，每 6 小时自动备份（gzip），可手动触发/下载，按保留份数清理

## 技术栈

### 后端
| 类别 | 选型 |
|------|------|
| 语言 | Go 1.26.4 |
| Web 框架 | Gin v1.12 |
| ORM | GORM v1.31 + MySQL Driver |
| 缓存 / 在线状态 | Redis v9（go-redis） |
| 鉴权 | JWT（golang-jwt/v5）+ bcrypt |
| 配置 | Viper |
| 日志 | slog + Lumberjack 滚动文件 |
| 邮件 | net/smtp + crypto/tls（QQ 邮箱 465 隐式 TLS） |
| 测试 | testify |

### 前端
| 类别 | 选型 |
|------|------|
| 框架 | React 19 + TypeScript 6 |
| 构建 | Vite 8 |
| 路由 | react-router-dom v7 |
| 状态管理 | Zustand v5 |
| HTTP | axios |
| 样式 | Tailwind CSS v4（CSS-first 主题，自定义 Markdown 排版） |
| Markdown | @uiw/react-md-editor + react-markdown + remark-gfm + react-syntax-highlighter |
| 通知 | react-hot-toast |
| 时间 | date-fns |

## 目录结构

```
ayane-forum/
├── cmd/forum/main.go              # 主程序入口
├── internal/
│   ├── config/                    # 配置加载（Viper）
│   ├── handler/                   # HTTP 处理器层
│   ├── middleware/                # 中间件（Auth / RequireRole / Recovery / RequestLog）
│   ├── model/                     # GORM 数据模型（11 文件，16 张表）
│   ├── repository/                # 数据访问层（13 个 repo）
│   ├── router/                    # 路由注册 + 依赖装配
│   └── service/                   # 业务逻辑层（12 个 service）
├── pkg/                           # 可复用工具包
│   ├── auth/                      # JWT + bcrypt
│   ├── db/                        # MySQL / Redis 连接
│   ├── email/                     # SMTP 发送
│   ├── errors/                    # 业务错误码
│   └── logger/                    # 日志初始化
├── web/                           # React 前端
│   └── src/
│       ├── api/                   # 9 个 API 模块
│       ├── components/            # 通用 / 布局 / 帖子组件
│       ├── hooks/                 # useAuth / usePolling / useGlobalPolling
│       ├── pages/                 # 12 个页面
│       ├── stores/                # Zustand stores
│       ├── types/                 # TS 类型
│       └── utils/                 # token / format 工具
├── docs/                          # 项目文档
├── config.yaml                    # 配置文件
├── Dockerfile / docker-compose.yml
├── start.ps1 / start.bat          # Windows 一键启动
└── stop.ps1 / stop.bat            # Windows 一键停止
```

## 快速开始

### 环境要求
- Go ≥ 1.26（仅开发/构建；生产部署包已内置二进制）
- Node.js ≥ 18（仅前端构建）
- MySQL 8.0
- Redis 7（**必需依赖**，不可用则后端无法启动）

### 生产部署（Linux，单进程）

下载部署包后：

```bash
# 包内没有顶层目录：解压到空目录后直接运行 install.sh
mkdir -p /tmp/ayane-forum-install
cd /tmp/ayane-forum-install
tar xzf /path/to/ayane-forum-linux-amd64.tar.gz
sudo bash install.sh
```

- 监听 `0.0.0.0:1171`（不绑定域名，所有 IP 可访问）
- 脚本会**自动检测并安装**缺失的 MySQL、Redis、curl，创建数据库并生成随机管理员密码
- 已有 MySQL/Redis 用 `--dsn` / `--redis`；`--no-deps` 可关闭自动安装，详见包内 `README-PRODUCTION.md`
- 升级时再次执行 `sudo bash install.sh`，保留配置/数据
- 数据库默认每 6 小时备份到 `/var/lib/ayane-forum/backups`，管理员后台「数据备份」可查看/下载

### Windows 一键启动（开发）

双击 `start.bat` 即可。脚本会：
1. 检查 MySQL（3306）和 Redis（6379）是否运行
2. 自动修复 Redis RDB 写盘问题
3. 启动后端 `go run ./cmd/forum/`（配置端口 10086，最多等 90s）
4. 启动前端 `npm run dev`（端口 1171，最多等 30s）
5. 打开浏览器

停止：双击 `stop.bat`。

### 手动启动

```bash
# 1. 启动 MySQL 和 Redis（如已通过 phpStudy / Docker 启动可跳过）

# 2. 后端（config.yaml 的 server.port，开发默认 10086）
go run ./cmd/forum/
# 监听 :10086

# 3. 前端
cd web
npm ci
npm run dev
# 监听 :1171，自动代理 /api 到 10086
```

### Docker 部署（可选）

```bash
cp config.yaml.example config.yaml
# 把 mysql.dsn 改成 forum:<你的密码>@tcp(mysql:3306)/forum?...（compose 里的 MySQL 服务名）
# 把 redis.addr 改成 redis:6379
docker-compose up -d
# app 容器内同时提供 API 和前端静态文件，映射 10086:10086
```

详见 [docs/部署指南.md](docs/部署指南.md)。

## 默认账号

开发环境的数据库、管理员账号等都在本地 `config.yaml` 中配置（该文件已加入 `.gitignore`，不会入库）。
生产部署由 `install.sh` 生成随机管理员密码，并在安装结束时打印；已有 admin 时不会覆盖。

## 配置

编辑 [config.yaml](config.yaml)，关键字段：

```yaml
server:
  port: 10086          # 开发/ Docker 使用 10086；生产 install.sh 生成 1171

web:
  dir: "web/dist"      # 生产为 /opt/ayane-forum/web/dist

mysql:
  dsn: "forum:你的密码@tcp(127.0.0.1:3306)/forum?charset=utf8mb4&parseTime=True&loc=Local"

redis:
  addr: "127.0.0.1:6379"

jwt:
  secret: "安装时随机生成"
  access_ttl: "24h"

admin:
  username: "admin"
  password: "安装时随机生成"

upload:
  dir: "uploads"
  max_size: 5242880    # 5MB

backup:
  dir: "backups"       # 生产 /var/lib/ayane-forum/backups
  interval_hours: 6    # 每 6 小时自动备份
  keep: 28             # 保留最近 28 份

smtp:                  # 邮箱验证码注册功能依赖此段
  host: "smtp.qq.com"
  port: 465
  username: "your@qq.com"
  password: "授权码"   # 不是邮箱登录密码
  from: "your@qq.com"
```

配置文件路径可用 `FORUM_CONFIG` 环境变量覆盖。

## 文档

- [架构设计](docs/架构设计.md) — 分层架构、依赖注入、中间件链、特色功能实现
- [数据库设计](docs/数据库设计.md) — 16 张表结构、索引、软删除策略
- [API 接口文档](docs/API接口文档.md) — 全部 60+ 路由、请求/响应格式
- [部署指南](docs/部署指南.md) — 生产安装包 / Windows / Docker / 手动部署

## 核心特色

1. **邮箱验证码注册** — Redis 频率限制（60s）+ 验证码 10min 有效 + QQ 邮箱隐式 TLS
2. **JWT 黑名单登出** — Redis 存 token 至过期，登出立即失效
3. **幂等交互** — 点赞 / 收藏 / 订阅全部 `ON CONFLICT DO NOTHING` + `RowsAffected` 判定
4. **楼层并发安全** — 评论 `NextFloor` 用 `SELECT FOR UPDATE` 锁帖行
5. **异步审计** — channel 缓冲 1024，满则丢弃不阻塞主业务，优雅关闭时排空
6. **在线状态** — 心跳 30s，Redis 60s TTL 自动掉线
7. **通知解耦** — Notifier 接口 + goroutine + recover，通知失败不影响主业务

## 许可证

本项目以 [MIT 许可证](LICENSE) 开源，Copyright (c) 2026 NEXUS-desig。
