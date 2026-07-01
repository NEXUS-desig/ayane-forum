# 玩家交流论坛

基于 Go + Gin + GORM + Redis 的游戏玩家交流论坛后端，支持版块帖子、楼中楼评论、点赞收藏订阅、实时通知、单聊私信、群聊、审计日志等功能。

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Go 1.24+ |
| Web 框架 | Gin |
| ORM | GORM |
| 数据库 | MySQL 8.0 |
| 缓存 | Redis 7 |
| 认证 | JWT (HMAC-SHA256) |
| 密码 | bcrypt |
| 日志 | slog + Lumberjack |
| 配置 | Viper |

## 快速开始

### 方式一：Docker Compose（推荐）

```bash
# 1. 创建配置文件
cp config.yaml.example config.yaml
# 编辑 config.yaml，将 MySQL DSN 改为 root:forum123@tcp(mysql:3306)/forum
# 将 Redis addr 改为 redis:6379

# 2. 一键启动
docker compose up -d

# 3. 查看日志
docker logs -f forum-app

# 4. 健康检查
curl http://localhost:8080/health
```

### 方式二：本地运行

```bash
# 前置：本地需运行 MySQL 8.0 和 Redis 7

# 1. 创建配置文件
cp config.yaml.example config.yaml
# 编辑 config.yaml，填入你的 MySQL 和 Redis 连接信息

# 2. 安装依赖
go mod download

# 3. 运行
go run ./cmd/forum

# 4. 或编译后运行
go build -o forum.exe ./cmd/forum
./forum.exe
```

服务默认监听 `:8080`，可通过 `FORUM_CONFIG` 环境变量指定配置文件路径。

## 默认管理员

首次启动时自动创建（幂等），凭据在 `config.yaml` 中配置：

- 用户名：`admin`
- 密码：`admin123`

**生产环境务必修改默认密码。**

## API 接口

### 公开接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| POST | `/api/register` | 注册 |
| POST | `/api/login` | 登录 |

### 已登录接口（需 Bearer Token）

#### 用户

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/logout` | 登出（token 加入黑名单） |
| GET | `/api/profile` | 获取个人资料 |
| PUT | `/api/profile` | 修改资料 |
| PUT | `/api/password` | 修改密码 |
| GET | `/api/users/:id/online` | 查询用户在线状态 |

#### 版块

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/categories` | 版块列表 |
| GET | `/api/categories/:id` | 版块详情 |
| GET | `/api/categories/:id/posts` | 版块下帖子列表 |

#### 帖子

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/posts` | 帖子列表（按浏览量排序） |
| GET | `/api/posts/:id` | 帖子详情 |
| POST | `/api/posts` | 发帖 |
| PUT | `/api/posts/:id` | 编辑帖子 |
| DELETE | `/api/posts/:id` | 删除帖子 |

#### 评论（楼中楼）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/comments` | 发表评论 |
| DELETE | `/api/comments/:id` | 删除评论 |
| GET | `/api/posts/:id/comments` | 帖子评论列表（分页） |
| GET | `/api/comments/:id/replies` | 楼中楼回复列表 |

#### 点赞 / 收藏 / 订阅

| 方法 | 路径 | 说明 |
|------|------|------|
| POST/DELETE | `/api/posts/:id/likes` | 点赞/取消点赞帖子 |
| POST/DELETE | `/api/comments/:id/likes` | 点赞/取消点赞评论 |
| POST/DELETE | `/api/posts/:id/favorites` | 收藏/取消收藏帖子 |
| GET | `/api/me/favorites` | 我的收藏列表 |
| POST/DELETE | `/api/categories/:id/subscriptions` | 订阅/取消订阅版块 |
| POST/DELETE | `/api/posts/:id/subscriptions` | 订阅/取消订阅帖子 |
| GET | `/api/me/subscriptions/posts` | 已订阅帖子列表 |

#### 通知

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/notifications/unread` | 未读通知列表（分页） |
| GET | `/api/notifications/unread/count` | 未读数量 |
| PUT | `/api/notifications/:id/read` | 标记单条已读 |
| PUT | `/api/notifications/read-all` | 全部标记已读 |

#### 单聊私信

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/conversations` | 创建/获取会话 |
| POST | `/api/conversations/messages` | 按用户发送消息 |
| GET | `/api/conversations` | 会话列表 |
| GET | `/api/conversations/unread` | 未读计数 |
| POST | `/api/conversations/sync-unread` | 从 DB 同步未读数 |
| POST | `/api/conversations/:id/messages` | 会话内发消息 |
| GET | `/api/conversations/:id/messages` | 消息记录（分页） |
| PUT | `/api/conversations/:id/read` | 标记已读 |

#### 在线状态

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/presence/heartbeat` | 心跳上报 |
| GET | `/api/presence/online/:user_id` | 查询在线状态 |

#### 群聊

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/chat/my-groups` | 我的群列表 |
| GET | `/api/chat/group-unread` | 群聊未读计数 |
| POST | `/api/chat/groups` | 创建群 |
| PUT | `/api/chat/groups/:id` | 修改群信息 |
| DELETE | `/api/chat/groups/:id` | 解散群 |
| POST | `/api/chat/groups/:id/members` | 添加成员 |
| DELETE | `/api/chat/groups/:id/members/:user_id` | 踢出成员 |
| GET | `/api/chat/groups/:id/members` | 成员列表 |
| POST | `/api/chat/groups/:id/messages` | 发送群消息 |
| GET | `/api/chat/groups/:id/messages` | 群消息记录 |

### 版主及以上（role >= 1）

| 方法 | 路径 | 说明 |
|------|------|------|
| PUT | `/api/posts/:id/status` | 修改帖子状态（加精/锁定） |

### 管理员（role >= 2）

| 方法 | 路径 | 说明 |
|------|------|------|
| PUT | `/api/categories` | 创建版块 |
| PUT | `/api/categories/:id` | 修改版块 |
| DELETE | `/api/categories/:id` | 删除版块 |
| PUT | `/api/role` | 修改用户角色 |

## 用户角色

| 角色 | 值 | 权限 |
|------|----|------|
| 普通用户 | 0 | 发帖/评论/点赞/收藏/私信/群聊 |
| 版主 | 1 | 上述 + 修改帖子状态 |
| 管理员 | 2 | 上述 + 版块管理 + 角色管理 |

## 项目结构

```
.
├── cmd/forum/main.go          # 主程序入口
├── config.yaml.example        # 配置模板
├── docker-compose.yml         # Docker 编排
├── Dockerfile                 # 多阶段构建
├── go.mod / go.sum
├── internal/
│   ├── config/                # 配置加载（Viper）
│   ├── handler/               # HTTP 处理器
│   ├── middleware/            # 中间件（Auth/Recovery/RequestLog）
│   ├── model/                 # 数据模型（16 张表）
│   ├── repository/            # 数据访问层
│   ├── router/                # 路由注册
│   └── service/               # 业务逻辑层
├── pkg/
│   ├── auth/                  # JWT 签发/校验 + bcrypt
│   ├── db/                    # MySQL/Redis 连接
│   ├── errors/                # 错误码定义
│   └── logger/                # 日志初始化
└── docs/                      # 设计文档与实现计划
```

## 数据表

| 表名 | 说明 |
|------|------|
| users | 用户 |
| categories | 版块 |
| posts | 帖子 |
| comments | 评论（楼中楼） |
| post_likes | 帖子点赞 |
| comment_likes | 评论点赞 |
| post_favorites | 帖子收藏 |
| category_subscriptions | 版块订阅 |
| post_subscriptions | 帖子订阅 |
| notifications | 通知 |
| conversations | 单聊会话 |
| messages | 单聊消息 |
| chat_groups | 群聊 |
| chat_group_members | 群成员 |
| chat_group_messages | 群消息 |
| audit_logs | 审计日志 |

## 开发

```bash
# 运行测试
go test ./...

# 编译检查
go build ./...

# 代码检查
go vet ./...
```

## 设计亮点

- **幂等交互**：点赞/收藏/订阅使用 `ON CONFLICT DO NOTHING` + `RowsAffected` 判定
- **楼层锁定**：评论创建使用 `SELECT FOR UPDATE` 防止楼层号并发冲突
- **异步通知**：Notifier 接口解耦，评论/点赞触发通知不阻塞主流程
- **异步审计**：buffered channel (1024) + 批量写入 + 优雅关闭排空
- **JWT 黑名单**：登出时 token 写入 Redis（TTL = 剩余有效期），中间件校验
- **在线状态**：Redis TTL 60s 心跳，掉线自动消失
- **未读计数**：Redis hash 维护，DB 兜底重算（SyncUnread）
