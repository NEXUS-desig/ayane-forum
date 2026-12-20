# API 接口文档

## 通用约定

### Base URL
```
http://localhost:8080
```

### 鉴权
除 `/health`、`/api/register`、`/api/register/email`、`/api/auth/send-code`、`/api/login` 外，所有接口需在请求头携带 JWT：
```
Authorization: Bearer <token>
```

### 统一响应格式

**成功**：
```json
{ "code": 0, "msg": "ok", "data": <data> }
```

**错误**：
```json
{ "code": <业务码>, "msg": "<消息>" }
```
HTTP 状态码由错误类型决定（400 / 401 / 403 / 404 / 409 / 429 / 500）。

### 分页约定
- 请求参数：`page`（从 1 开始）、`size`（默认 10，最大 50）
- 响应结构：
```json
{
  "list": [...],
  "total": 100,
  "page": 1,
  "size": 10
}
```

### 角色值
| 值 | 角色 |
|----|------|
| 0 | 普通用户 |
| 1 | 版主 |
| 2 | 管理员 |

---

## 1. 健康检查

### GET /health
无需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "mysql": "ok", "redis": "ok" } }
```

---

## 2. 认证

### POST /api/register
用户名注册。无需鉴权。

**请求体**：
```json
{
  "username": "alice",
  "password": "pass123",
  "nickname": "Alice"
}
```
- `username`：必填，3-50 字符
- `password`：必填，至少 6 位
- `nickname`：可选，最长 50，空则用 username

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "id": 1, "username": "alice", "email": "", "nickname": "Alice",
    "avatar_color": "#4A90E2", "role": 0, "signature": "",
    "post_count": 0, "created_at": "2026-07-02T10:00:00Z"
  }
}
```

**错误**：
| 业务码 | HTTP | 说明 |
|--------|------|------|
| 400 | 400 | 参数错误 |
| 409 | 409 | 用户名已存在 |

---

### POST /api/register/email
邮箱验证码注册。无需鉴权。

**请求体**：
```json
{
  "username": "alice",
  "email": "alice@qq.com",
  "password": "pass123",
  "code": "123456",
  "nickname": "Alice"
}
```
- `code`：必填，长度必须 6
- `email`：必填，合法邮箱格式

**响应**：同 `/api/register`

**错误**：
| 业务码 | HTTP | 说明 |
|--------|------|------|
| 40001 | 400 | 密码至少 6 位 |
| 40002 | 400 | 邮箱格式不正确 |
| 40003 | 400 | 该邮箱已被注册 |
| 40004 | 400 | 用户名长度需 3-50 |
| 40005 | 400 | 验证码已过期，请重新获取 |
| 40006 | 400 | 验证码错误 |
| 40007 | 400 | 用户名已被占用 |

---

### POST /api/auth/send-code
发送邮箱验证码。无需鉴权。

**请求体**：
```json
{ "email": "alice@qq.com" }
```

**响应**：
```json
{ "code": 0, "msg": "ok", "data": null }
```

**错误**：
| 业务码 | HTTP | 说明 |
|--------|------|------|
| 40002 | 400 | 邮箱格式不正确 |
| 40003 | 400 | 该邮箱已被注册 |
| 42901 | 429 | 验证码已发送，请 60 秒后重试 |
| 50001 | 500 | 邮件服务未配置 |
| 50002 | 500 | 邮件发送失败 |

**说明**：
- 频率限制：同一邮箱 60 秒内不可重复发送
- 验证码有效期：10 分钟
- 验证码格式：6 位数字

---

### POST /api/login
登录。无需鉴权。

**请求体**：
```json
{ "username": "alice", "password": "pass123" }
```

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "token": "eyJhbGciOi...",
    "user": {
      "id": 1, "username": "alice", "nickname": "Alice",
      "avatar_color": "#4A90E2", "role": 0,
      "post_count": 0, "signature": ""
    }
  }
}
```

**错误**：
| 业务码 | HTTP | 说明 |
|--------|------|------|
| 40101 | 401 | 用户名或密码错误 |

---

### POST /api/auth/logout
登出（token 加入黑名单）。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": null }
```

---

## 3. 用户

### GET /api/profile
获取当前用户资料。需鉴权。

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "id": 1, "username": "alice", "email": "alice@qq.com",
    "nickname": "Alice", "avatar_color": "#4A90E2",
    "role": 0, "signature": "Hello", "post_count": 5,
    "created_at": "2026-07-02T10:00:00Z"
  }
}
```

---

### PUT /api/profile
修改资料。需鉴权。

**请求体**：
```json
{
  "nickname": "NewName",
  "avatar_color": "#FF6600",
  "signature": "新签名"
}
```

**响应**：
```json
{ "code": 0, "msg": "ok", "data": null }
```

---

### PUT /api/password
修改密码。需鉴权。

**请求体**：
```json
{ "old_password": "pass123", "new_password": "newpass123" }
```

**响应**：
```json
{ "code": 0, "msg": "ok", "data": null }
```

**错误**：401 旧密码错误

---

### GET /api/users/:id/online
查询用户在线状态。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "online": true } }
```

---

### PUT /api/role
修改用户角色。**管理员**。

**请求体**：
```json
{ "user_id": 2, "role": 1 }
```

**响应**：
```json
{ "code": 0, "msg": "ok", "data": null }
```

**错误**：403 权限不足 / 不能改自己

---

## 4. 版块

### GET /api/categories
版块列表。需鉴权。

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": [
    { "id": 1, "name": "综合讨论", "description": "...", "sort_order": 0, "post_count": 10 }
  ]
}
```

---

### GET /api/categories/:id
版块详情。需鉴权。

---

### PUT /api/categories
创建版块。**管理员**。

**请求体**：
```json
{ "name": "新版块", "description": "描述", "sort_order": 1 }
```

---

### PUT /api/categories/:id
修改版块。**管理员**。

---

### DELETE /api/categories/:id
删除版块。**管理员**。

---

### GET /api/categories/:id/posts
版块下帖子分页。需鉴权。

**查询参数**：`page=1&size=10`

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "list": [
      {
        "id": 1, "category_id": 1, "user_id": 1,
        "title": "帖子标题", "reply_count": 5, "view_count": 100,
        "like_count": 3, "favorite_count": 1,
        "last_reply_at": "2026-07-02T11:00:00Z",
        "last_reply_user_id": 2, "status": 0,
        "liked": false, "favorited": false, "subscribed": true
      }
    ],
    "total": 50, "page": 1, "size": 10
  }
}
```

---

## 5. 帖子

### POST /api/posts
发帖。需鉴权。

**请求体**：
```json
{ "category_id": 1, "title": "标题", "content": "Markdown 内容" }
```

**响应**：返回完整 Post 对象

**事务**：
- 写 post
- category.post_count + 1
- user.post_count + 1
- 作者自动订阅帖子

---

### GET /api/posts/:id
帖子详情。需鉴权。

**响应**：Post 对象（含 liked / favorited / subscribed 状态）

**说明**：
- 浏览计数用 Redis SetNX 5 分钟锁去重，异步 +1
- 帖子被锁定（status=1）不影响查看

---

### PUT /api/posts/:id
编辑帖子。需鉴权（作者本人）。

**请求体**：
```json
{ "title": "新标题", "content": "新内容" }
```

---

### DELETE /api/posts/:id
删除帖子。需鉴权（作者本人或管理员）。

**事务**：
- 软删 post
- category.post_count - 1
- user.post_count - 1
- 异步落审计

---

### GET /api/posts
当前用户帖子分页。需鉴权。

**查询参数**：`page=1&size=10`

---

### PUT /api/posts/:id/status
修改帖子状态。**版主及以上**。

**请求体**：
```json
{ "status": 2 }
```
- 0=正常 / 1=锁定 / 2=加精

---

## 6. 评论

### POST /api/comments
发评论 / 楼中楼。需鉴权。

**请求体**：
```json
{
  "post_id": 1,
  "parent_id": 0,
  "content": "评论内容"
}
```
- `parent_id`：0 表示主楼层，非 0 表示楼中楼回复

**事务**：
- 校验帖子存在且未锁定
- 校验 parent_id 存在且属同帖
- `NextFloor`（FOR UPDATE 锁帖行）取楼层号
- 写评论
- 更新帖 reply_count / last_reply_at / last_reply_user_id
- 评论者自动订阅该帖（幂等）
- 事务外 goroutine 触发 `OnCommentCreated` 通知

**响应**：返回 Comment 对象

---

### DELETE /api/comments/:id
删除评论。需鉴权（作者本人或版主以上）。

---

### GET /api/posts/:id/comments
帖子主楼层分页。需鉴权。

**查询参数**：`page=1&size=20`

**说明**：只返回 `parent_id IS NULL` 的主楼层，按 `floor ASC` 排序。

---

### GET /api/comments/:id/replies
楼中楼回复分页。需鉴权。

**查询参数**：`page=1&size=20`

**说明**：按 `created_at ASC` 排序。

---

## 7. 点赞

### POST /api/posts/:id/likes
点赞帖子。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "liked": true, "like_count": 11 } }
```

**说明**：
- 幂等（`ON CONFLICT DO NOTHING`）
- 仅本次新插入时 `like_count + 1`
- 点赞者 ≠ 作者时触发 `OnPostLiked` 通知

---

### DELETE /api/posts/:id/likes
取消点赞帖子。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "liked": false, "like_count": 10 } }
```

---

### POST /api/comments/:id/likes
点赞评论。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "liked": true, "like_count": 6 } }
```

---

### DELETE /api/comments/:id/likes
取消点赞评论。需鉴权。

---

## 8. 收藏

### POST /api/posts/:id/favorites
收藏帖子。需鉴权。幂等。

---

### DELETE /api/posts/:id/favorites
取消收藏。需鉴权。

---

### GET /api/me/favorites
我的收藏分页。需鉴权。

**查询参数**：`page=1&size=10`

**响应**：Post 列表（过滤软删帖）

---

## 9. 订阅

### POST /api/categories/:id/subscriptions
订阅版块。需鉴权。幂等。

---

### DELETE /api/categories/:id/subscriptions
取消订阅版块。需鉴权。

---

### POST /api/posts/:id/subscriptions
订阅帖子。需鉴权。幂等。

---

### DELETE /api/posts/:id/subscriptions
取消订阅帖子。需鉴权。

---

### GET /api/me/subscriptions/posts
已订阅帖子流。需鉴权。

**查询参数**：`page=1&size=10`

---

## 10. 通知

### GET /api/notifications/unread
未读通知分页。需鉴权。

**查询参数**：`page=1&size=20`

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "list": [
      {
        "id": 1, "user_id": 1, "type": 0, "actor_id": 2,
        "target_type": 0, "target_id": 5,
        "read": false, "created_at": "2026-07-02T12:00:00Z"
      }
    ],
    "total": 5, "page": 1, "size": 20
  }
}
```

**通知类型 type**：
- 0=回复（评论）
- 1=点赞（帖子）
- 2=提及
- 3=系统

**目标类型 target_type**：
- 0=帖子
- 1=评论
- 2=消息

---

### GET /api/notifications/unread/count
未读通知数。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "count": 5 } }
```

---

### PUT /api/notifications/:id/read
标记单条已读。需鉴权。

**说明**：校验通知归属（防越权），幂等（已读直接返回）。

---

### PUT /api/notifications/read-all
全部已读。需鉴权。

---

## 11. 单聊私信

### POST /api/conversations
获取或创建会话。需鉴权。

**请求体**：
```json
{ "peer_id": 2 }
```

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "id": 1, "user1_id": 1, "user2_id": 2,
    "last_message_at": "2026-07-02T12:00:00Z",
    "last_message": "你好",
    "unread_count": 2,
    "other_user": { "id": 2, "username": "bob", ... },
    "last_message_user": { "id": 2, "username": "bob", ... }
  }
}
```

**说明**：会话规范化（user1_id < user2_id），联合唯一索引兜底并发。

---

### POST /api/conversations/messages
按用户发消息（自动创建会话）。需鉴权。

**请求体**：
```json
{ "receiver_id": 2, "content": "你好" }
```

---

### GET /api/conversations
会话列表。需鉴权。

**查询参数**：`page=1&size=20`

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "list": [
      {
        "id": 1, "user1_id": 1, "user2_id": 2,
        "last_message_at": "...",
        "last_message": "...",
        "unread_count": 2,
        "other_user": {...},
        "last_message_user": {...}
      }
    ],
    "total": 5, "page": 1, "size": 20
  }
}
```

**说明**：批量取最后消息（Raw SQL MAX(id) GROUP BY）+ Redis 未读 map + 批量取用户，避免 N+1。

---

### GET /api/conversations/unread
未读数 map。需鉴权。

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": { "1": 2, "3": 0, "5": 1 }
}
```

---

### POST /api/conversations/sync-unread
从 DB 重算未读数覆盖 Redis。需鉴权。

**说明**：登录时调用，防止 Redis 数据丢失导致未读数异常。用 Redis TxPipeline 原子覆盖。

---

### POST /api/conversations/:id/messages
会话内发消息。需鉴权。

**请求体**：
```json
{ "content": "消息内容" }
```

**事务**：
- 写 message
- 更新 conversation.last_message_at
- 事务外对接收方 Redis 未读 +1

---

### GET /api/conversations/:id/messages
消息分页。需鉴权。

**查询参数**：`page=1&size=20`

**说明**：
- 校验是会话成员
- 第一页拉取时自动调 markReadInternal（标记对方未读消息已读 + 重置 Redis 未读）

---

### PUT /api/conversations/:id/read
标记会话已读。需鉴权。

---

## 12. 在线状态

### POST /api/presence/heartbeat
心跳。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": null }
```

**说明**：Redis `SET online:<user_id> "1" EX 60`，60s TTL。

---

### GET /api/presence/online/:user_id
查询在线状态。需鉴权。

**响应**：
```json
{ "code": 0, "msg": "ok", "data": { "online": true } }
```

---

## 13. 群聊

### POST /api/chat/groups
建群。需鉴权。

**请求体**：
```json
{ "name": "群名", "avatar_color": "#FF6600" }
```
- `avatar_color`：必填，长度 7（`#RRGGBB`）

**事务**：
- 建群
- 群主以 `GroupRoleOwner` 入群
- member_count = 1
- 事务外初始化群主未读为 0

**响应**：返回 ChatGroup 对象

---

### PUT /api/chat/groups/:id
修改群名 / 公告。需鉴权（群主或群管理员）。

**请求体**：
```json
{ "name": "新群名", "announcement": "新公告" }
```

---

### DELETE /api/chat/groups/:id
解散群。需鉴权（仅群主）。

**事务**：
- 删消息
- 删成员
- 删群
- 事务外清理所有成员 Redis 群未读
- 落审计

---

### POST /api/chat/groups/:id/members
加成员。需鉴权（群主或群管理员）。

**请求体**：
```json
{ "user_id": 5 }
```

**说明**：入群时未读初始化为当前群消息总数。

---

### DELETE /api/chat/groups/:id/members/:user_id
踢成员。需鉴权（群主或群管理员，且 `target.Role < operator.Role`）。

---

### GET /api/chat/groups/:id/members
成员列表。需鉴权（群成员）。

**查询参数**：`page=1&size=50`

**响应**：返回 User 对象数组（JOIN users 表，过滤软删）

---

### POST /api/chat/groups/:id/messages
发群消息。需鉴权（群成员）。

**请求体**：
```json
{ "content": "消息内容" }
```

**事务**：
- 写消息
- 更新 group.last_message_at
- 事务外遍历其他成员 `IncrGroupUnread`

---

### GET /api/chat/groups/:id/messages
群消息分页。需鉴权（群成员）。

**查询参数**：`page=1&size=20`

**说明**：
- 按 `created_at ASC` 排序
- 记录已读位置（`SetGroupRead`）+ 重置该群未读
- 批量富化 sender

---

### GET /api/chat/my-groups
我的群列表。需鉴权。

**查询参数**：`page=1&size=20`

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": {
    "list": [
      {
        "id": 1, "name": "群名", "owner_id": 1,
        "avatar_color": "#FF6600", "announcement": null,
        "member_count": 5, "last_message_at": "...",
        "unread_count": 3,
        "last_message": { "id": 10, "sender_id": 2, "content": "...", "sender": {...} }
      }
    ],
    "total": 2, "page": 1, "size": 20
  }
}
```

---

### GET /api/chat/group-unread
群未读数 map。需鉴权。

**响应**：
```json
{
  "code": 0, "msg": "ok",
  "data": { "1": 3, "2": 0, "3": 1 }
}
```

---

## 路由总览

| Method | Path | 鉴权 | 说明 |
|--------|------|------|------|
| GET | /health | 无 | 健康检查 |
| POST | /api/register | 无 | 用户名注册 |
| POST | /api/register/email | 无 | 邮箱验证码注册 |
| POST | /api/auth/send-code | 无 | 发送验证码 |
| POST | /api/login | 无 | 登录 |
| POST | /api/auth/logout | 登录 | 登出 |
| GET | /api/profile | 登录 | 当前用户资料 |
| PUT | /api/profile | 登录 | 修改资料 |
| PUT | /api/password | 登录 | 修改密码 |
| GET | /api/users/:id/online | 登录 | 查询在线状态 |
| GET | /api/categories | 登录 | 版块列表 |
| GET | /api/categories/:id | 登录 | 版块详情 |
| GET | /api/categories/:id/posts | 登录 | 版块下帖子 |
| PUT | /api/categories | 管理员 | 创建版块 |
| PUT | /api/categories/:id | 管理员 | 修改版块 |
| DELETE | /api/categories/:id | 管理员 | 删除版块 |
| POST | /api/posts | 登录 | 发帖 |
| GET | /api/posts/:id | 登录 | 帖子详情 |
| PUT | /api/posts/:id | 登录 | 编辑帖子 |
| DELETE | /api/posts/:id | 登录 | 删除帖子 |
| GET | /api/posts | 登录 | 当前用户帖子 |
| PUT | /api/posts/:id/status | 版主 | 改帖子状态 |
| POST | /api/comments | 登录 | 发评论 |
| DELETE | /api/comments/:id | 登录 | 删评论 |
| GET | /api/posts/:id/comments | 登录 | 主楼层列表 |
| GET | /api/comments/:id/replies | 登录 | 楼中楼回复 |
| POST | /api/posts/:id/likes | 登录 | 点赞帖子 |
| DELETE | /api/posts/:id/likes | 登录 | 取消点赞帖子 |
| POST | /api/comments/:id/likes | 登录 | 点赞评论 |
| DELETE | /api/comments/:id/likes | 登录 | 取消点赞评论 |
| POST | /api/posts/:id/favorites | 登录 | 收藏帖子 |
| DELETE | /api/posts/:id/favorites | 登录 | 取消收藏 |
| GET | /api/me/favorites | 登录 | 我的收藏 |
| POST | /api/categories/:id/subscriptions | 登录 | 订阅版块 |
| DELETE | /api/categories/:id/subscriptions | 登录 | 取消订阅版块 |
| POST | /api/posts/:id/subscriptions | 登录 | 订阅帖子 |
| DELETE | /api/posts/:id/subscriptions | 登录 | 取消订阅帖子 |
| GET | /api/me/subscriptions/posts | 登录 | 已订阅帖子流 |
| GET | /api/notifications/unread | 登录 | 未读通知 |
| GET | /api/notifications/unread/count | 登录 | 未读通知数 |
| PUT | /api/notifications/:id/read | 登录 | 标记已读 |
| PUT | /api/notifications/read-all | 登录 | 全部已读 |
| POST | /api/conversations | 登录 | 获取/创建会话 |
| POST | /api/conversations/messages | 登录 | 按用户发消息 |
| GET | /api/conversations | 登录 | 会话列表 |
| GET | /api/conversations/unread | 登录 | 未读数 map |
| POST | /api/conversations/sync-unread | 登录 | DB 重算覆盖 Redis |
| POST | /api/conversations/:id/messages | 登录 | 会话内发消息 |
| GET | /api/conversations/:id/messages | 登录 | 消息分页 |
| PUT | /api/conversations/:id/read | 登录 | 标记会话已读 |
| POST | /api/presence/heartbeat | 登录 | 心跳 |
| GET | /api/presence/online/:user_id | 登录 | 查询在线状态 |
| POST | /api/chat/groups | 登录 | 建群 |
| PUT | /api/chat/groups/:id | 登录 | 修改群信息 |
| DELETE | /api/chat/groups/:id | 登录 | 解散群 |
| POST | /api/chat/groups/:id/members | 登录 | 加成员 |
| DELETE | /api/chat/groups/:id/members/:user_id | 登录 | 踢成员 |
| GET | /api/chat/groups/:id/members | 登录 | 成员列表 |
| POST | /api/chat/groups/:id/messages | 登录 | 发群消息 |
| GET | /api/chat/groups/:id/messages | 登录 | 群消息分页 |
| GET | /api/chat/my-groups | 登录 | 我的群列表 |
| GET | /api/chat/group-unread | 登录 | 群未读 map |
| PUT | /api/role | 管理员 | 修改用户角色 |

**注**：静态路径（`my-groups`、`group-unread`、`conversations/unread`、`conversations/messages`、`conversations/sync-unread`）在 `:id` 参数路由之前注册，避免被参数路由抢占。
