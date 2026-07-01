# 前端网站设计 Spec

- **日期**：2026-07-01
- **状态**：已确认，待生成实施计划
- **关联**：为现有 Go+Gin+GORM+Redis 后端（60+ API）配套前端

## 1. 目标与范围

为游戏玩家交流论坛后端做一个完整的浏览器前端网站，对接后端全部 60+ API，覆盖：

- 认证（注册/登录/登出）
- 版块浏览与帖子 CRUD
- 评论与楼中楼
- 点赞/收藏/订阅
- 通知（未读/已读）
- 单聊私信
- 群聊
- 在线状态
- 个人中心（资料/密码/我的收藏/我的订阅）
- 管理员面板（版块管理/角色管理）

实时性（通知/消息/在线状态）采用**轮询**实现，不改动后端。

## 2. 技术选型

| 项 | 选择 | 理由 |
|---|---|---|
| 框架 | React 18 + TypeScript | 组件化，生态成熟 |
| 构建 | Vite 5 | 快速 HMR，配置简单 |
| 路由 | React Router 6 | 标准 SPA 路由 |
| 状态管理 | Zustand | 轻量，比 Redux 简单 |
| 样式 | Tailwind CSS | 游戏风深色主题定制方便 |
| HTTP | axios | 拦截器统一处理 token/错误 |
| Markdown | react-markdown + @uiw/react-md-editor | 帖子正文渲染与编辑 |
| 代码高亮 | react-syntax-highlighter | 代码块高亮 |
| 时间 | date-fns | 时间格式化 |
| 条件 class | clsx | |
| Toast | react-hot-toast | 全局错误/成功提示 |

**不用** @tanstack/react-query：轮询场景用自定义 `usePolling` hook 更直接。

## 3. 目录结构

前端代码放在项目根 `web/` 目录下，与后端代码隔离。

```
web/
├── index.html
├── vite.config.ts        # 代理 /api → http://localhost:8080
├── tailwind.config.ts    # 深色主题色板
├── src/
│   ├── api/              # API 模块（按后端分组）
│   │   ├── request.ts    # axios 实例 + 拦截器
│   │   ├── auth.ts       # register/login/logout
│   │   ├── user.ts       # profile/password/online/role
│   │   ├── category.ts   # 版块 CRUD
│   │   ├── post.ts       # 帖子 CRUD + 列表
│   │   ├── comment.ts    # 评论 + 楼中楼
│   │   ├── interaction.ts # 点赞/收藏/订阅
│   │   ├── notification.ts
│   │   ├── conversation.ts # 私信单聊
│   │   ├── chat.ts       # 群聊
│   │   └── presence.ts   # 在线状态心跳
│   ├── stores/           # Zustand
│   │   ├── authStore.ts  # token/user/role + login/logout
│   │   ├── notifyStore.ts # 未读数（通知/私信/群聊）
│   │   └── uiStore.ts    # 侧边栏/主题等 UI 状态
│   ├── components/
│   │   ├── layout/       # Header/Sidebar/Footer/Layout
│   │   ├── common/       # Button/Input/Modal/Avatar/Badge/Loading/Skeleton
│   │   ├── post/         # PostCard/PostForm/CommentTree
│   │   └── chat/         # MessageBubble/ConversationList/MemberList
│   ├── pages/
│   │   ├── Home.tsx          # 首页：版块入口 + 热帖
│   │   ├── Category.tsx      # 版块详情：帖子列表
│   │   ├── PostDetail.tsx    # 帖子详情 + 评论楼中楼
│   │   ├── PostEdit.tsx      # 发帖/编辑
│   │   ├── Login.tsx
│   │   ├── Register.tsx
│   │   ├── Profile.tsx       # 个人中心（资料/收藏/订阅 tab）
│   │   ├── Notifications.tsx
│   │   ├── Chat.tsx          # 私信 + 群聊统一界面
│   │   └── Admin.tsx         # 管理员面板
│   ├── hooks/
│   │   ├── useAuth.ts        # 登录态守卫
│   │   ├── usePolling.ts     # 通用轮询 hook
│   │   └── useOnlineStatus.ts
│   ├── utils/
│   │   ├── token.ts          # localStorage token 管理
│   │   └── format.ts         # 时间/数字格式化
│   ├── App.tsx               # 路由表
│   └── main.tsx
```

## 4. 路由与页面

### 4.1 路由表

| 路径 | 页面 | 权限 | 说明 |
|---|---|---|---|
| `/` | Home | 公开 | 版块入口卡片 + 最新/热门帖列表 |
| `/login` `/register` | Login/Register | 公开 | 已登录自动跳首页 |
| `/category/:id` | Category | 公开 | 版块下帖子列表，分页/筛选 |
| `/post/:id` | PostDetail | 公开浏览 | 帖子正文 + 评论楼中楼；登录后可互动 |
| `/post/new` `/post/edit/:id` | PostEdit | 登录 | 发帖/编辑 |
| `/profile` | Profile | 登录 | 个人资料 + 修改密码 |
| `/profile/favorites` | Profile | 登录 | 我的收藏（tab） |
| `/profile/subscriptions` | Profile | 登录 | 我的订阅（tab） |
| `/notifications` | Notifications | 登录 | 未读/全部 tab，标记已读 |
| `/chat` | Chat | 登录 | 私信 + 群聊统一界面 |
| `/admin` | Admin | role≥2 | 版块管理 + 用户角色管理 |
| `*` | NotFound | 公开 | 404 |

### 4.2 布局结构

```
┌─────────────────────────────────────────┐
│ Header: Logo | 搜索 | 通知🔔 | 消息✉️ | 头像▼ │
├──────────┬──────────────────────────────┤
│ Sidebar  │   <Outlet/> 主内容区          │
│ 版块导航  │                              │
│ 我的订阅  │                              │
└──────────┴──────────────────────────────┘
```

- **Header** 全局固定，右上角：通知铃铛（带未读红点）、消息图标（带未读数）、用户头像下拉（个人中心/管理面板/登出）
- **Sidebar** 仅在登录后显示，含版块列表 + 我的订阅
- **Layout** 组件包裹 Header+Sidebar+Outlet，路由守卫在 Layout 层做

### 4.3 路由守卫

- `RequireAuth`：无 token 跳 `/login`
- `RequireAdmin`：校验 `role>=2`，否则跳首页
- 页面级懒加载：`const PostDetail = lazy(() => import('./pages/PostDetail'))`

### 4.4 Chat 页面布局（左右分栏）

```
┌─────────────┬───────────────────────┐
│ 会话列表     │  消息区                │
│ - 私信 tab  │  ┌─────────────────┐  │
│ - 群聊 tab  │  │ 消息气泡滚动区   │  │
│             │  └─────────────────┘  │
│             │  [输入框]    [发送]    │
└─────────────┴───────────────────────┘
```

## 5. 状态管理

### 5.1 authStore

```ts
interface AuthState {
  token: string | null
  user: { id: number; username: string; nickname: string; avatar: string; role: number } | null
  isAuthed: boolean
  login: (token: string, user: User) => void
  logout: () => void           // 清 token + 调 /auth/logout 加黑名单
  updateProfile: (patch: Partial<User>) => void
}
// token 持久化到 localStorage，启动时 rehydrate
```

### 5.2 notifyStore

```ts
interface NotifyState {
  unreadCount: number          // 通知未读
  messageUnread: number        // 私信未读
  groupUnread: number          // 群聊未读
  setUnread: (type, n) => void
  decrement: (type, n) => void // 读一条就 -1
}
```

### 5.3 uiStore

侧边栏折叠状态等 UI 状态（轻量）。

## 6. API 层

### 6.1 axios 实例 + 拦截器

```ts
const request = axios.create({ baseURL: '/api', timeout: 15000 })

// 请求拦截：自动注入 token
request.interceptors.request.use(cfg => {
  const token = useAuthStore.getState().token
  if (token) cfg.headers.Authorization = `Bearer ${token}`
  return cfg
})

// 响应拦截：统一错误处理
request.interceptors.response.use(
  res => res.data,                    // 直接返回 data
  err => {
    if (err.response?.status === 401) {
      useAuthStore.getState().logout()
      window.location.href = '/login'
    }
    toast.error(err.response?.data?.message || '请求失败')
    return Promise.reject(err)
  }
)
```

### 6.2 API 模块

共 10 个 api 文件，每个对应后端一组端点，方法名与端点一一映射。示例（`post.ts`）：

```ts
export const postApi = {
  list: (params: { category_id?: number; page: number; size: number }) =>
    request.get('/posts', { params }),
  get: (id: number) => request.get(`/posts/${id}`),
  create: (data: { category_id: number; title: string; content: string }) =>
    request.post('/posts', data),
  listByCategory: (id: number, page: number) =>
    request.get(`/categories/${id}/posts`, { params: { page } }),
  delete: (id: number) => request.delete(`/posts/${id}`),
}
```

### 6.3 错误码处理

后端 `pkg/errors/errors.go` 定义错误码，前端拦截器根据 `code` 字段映射中文提示。

## 7. 轮询调度

### 7.1 通用 usePolling hook

```ts
function usePolling(fn: () => Promise<void>, interval: number, enabled = true) {
  useEffect(() => {
    if (!enabled) return
    fn()                              // 立即执行一次
    const timer = setInterval(fn, interval)
    return () => clearInterval(timer)
  }, [fn, interval, enabled])
}
```

### 7.2 轮询项总表

| 轮询项 | 端点 | 间隔 | 触发条件 | 作用 |
|---|---|---|---|---|
| 通知未读数 | `GET /notifications/unread/count` | 30s | 登录后 | Header 铃铛红点 |
| 私信未读 | `GET /conversations/unread` | 15s | 登录后 | Header 消息图标红点 |
| 群聊未读 | `GET /chat/group-unread` | 15s | 登录后 | 同上 |
| 在线心跳 | `POST /presence/heartbeat` | 30s | 登录后 | 维持自己在线状态 |
| 当前会话消息 | `GET /conversations/:id/messages` | 5s | 在 Chat 页且会话激活 | 拉新消息 |
| 当前群消息 | `GET /chat/groups/:id/messages` | 5s | 在 Chat 页且群激活 | 拉新消息 |
| 对方在线状态 | `GET /presence/online/:user_id` | 20s | 在 Chat 页 | 显示对方在线 |

### 7.3 轮询优化

- `usePolling` 内部用 `document.visibilityState` —— 页面切到后台时暂停所有轮询，回到前台立即执行一次再恢复
- 组件卸载自动清理 `clearInterval`
- 同一端点不重复启动（用 store 状态去重）

## 8. 关键交互流程

### 8.1 发帖

`/post/new` → 选版块（下拉，来自 `GET /categories`）→ 填标题/正文（markdown 编辑器）→ 提交 `POST /posts` → 成功跳转 `/post/:id`

### 8.2 点赞/收藏/订阅（乐观更新）

点击瞬间本地状态立即翻转（按钮变色+计数±1）→ 后台发请求，失败则回滚 + toast 提示。

### 8.3 评论楼中楼

树形结构渲染，每条评论卡左侧 `border-l-2`，子评论缩进 24px。「回复」按钮原地展开输入框 → 提交 `POST /comments`（带 `parent_id`）。展开子评论：`GET /comments/:id/replies`，懒加载。

### 8.4 私信/群聊发送

输入框回车发送（Shift+Enter 换行）。发送后立即把消息追加到本地列表（不等轮询），滚动到底部。轮询拉到的消息与本地去重（按 `id`）。

### 8.5 通知处理

点击通知 → `PUT /notifications/:id/read` → 本地未读数 -1。「全部已读」→ `PUT /notifications/read-all` → 未读清零。Header 铃铛红点随未读数变化（>99 显示 `99+`）。

### 8.6 登录/登出

- 登录成功：存 token + user 到 store + localStorage → 跳首页 → 启动全局轮询
- 登出：调 `POST /auth/logout`（后端把 token 加入 Redis 黑名单）→ 清 store + localStorage → 跳 `/login` → 停止所有轮询

### 8.7 401 过期处理

拦截器捕获 401 → 自动登出 → 跳登录页 → toast「登录已过期，请重新登录」

### 8.8 Loading 与空状态

- 列表加载：骨架屏（Skeleton 组件，灰色块 + 闪烁动画）
- 空状态：居中插画 + 文案 + 引导按钮
- 按钮提交：spinner + 禁用防重复点击

## 9. 视觉风格（深色游戏风）

### 9.1 色彩系统

```ts
// tailwind.config.ts
colors: {
  bg: {
    base:    '#0a0e1a',   // 页面最底层
    surface: '#131826',   // 卡片/侧边栏
    raised:  '#1c2333',   // 悬浮卡片/输入框
    hover:   '#252d40',   // hover 态
  },
  primary: {              // 电光紫——主色调
    DEFAULT: '#7c3aed',
    hover:   '#6d28d9',
    glow:    '#a78bfa',
  },
  accent: {               // 霓虹青——辅助点缀
    DEFAULT: '#06b6d4',
    online:  '#22c55e',   // 在线绿
  },
  danger:  '#ef4444',
  warning: '#f59e0b',
  text: {
    primary:   '#f1f5f9',
    secondary: '#94a3b8',
    muted:     '#64748b',
  },
  border: '#2a3344',
}
```

### 9.2 字体

- 标题：`'Orbitron', sans-serif`（科技感无衬线，仅用于 Logo/大标题）
- 正文：`'Inter', 'Microsoft YaHei', sans-serif`

### 9.3 核心视觉元素

1. **发光效果**：主按钮 `box-shadow: 0 0 20px rgba(124,58,237,0.4)`；在线头像绿色光晕；活跃导航项左侧 3px 紫色发光条；帖子卡片 hover 边框变紫 + 轻微发光
2. **渐变点缀**：Header 底部 1px 紫色发光线；Logo 紫青渐变文字；热度徽章橙红渐变
3. **卡片设计**：`bg-bg-surface` + `border border-border` + 圆角 8px；hover 时 `border-primary/50` + 上移 + 发光
4. **头像与状态**：圆形头像 + 右下角在线状态点（绿=在线/灰=离线）；角色徽章（管理员红/版主橙/普通灰）

### 9.4 布局尺寸

- 内容最大宽度 `max-w-7xl mx-auto`
- Header 高 64px 固定
- Sidebar 宽 240px（可折叠到 64px 仅图标）
- 圆角统一 8px，按钮 6px

### 9.5 响应式

- 桌面（≥1024px）：完整三栏
- 平板（768-1024px）：侧边栏默认折叠
- 移动（<768px）：侧边栏抽屉式，单列布局

## 10. 开发与部署

### 10.1 开发配置

`vite.config.ts`：
```ts
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
      '/health': { target: 'http://localhost:8080', changeOrigin: true },
    },
  },
})
```

开发时：后端 `:8080` + 前端 `:5173`，前端通过 proxy 转发 API，无跨域问题。

### 10.2 生产构建

```bash
cd web
npm run build      # 产物到 web/dist/
```

部署方案：
- 方案 1（推荐前期）：`web/dist/` 用 nginx 托管，反代 `/api` 到后端
- 方案 2：把 `web/dist/` 拷到 Go 后端 `static/` 目录，后端 `r.Static("./static")` 托管（单端口）

### 10.3 依赖清单

```
react react-dom react-router-dom
zustand axios tailwindcss @tailwindcss/typography
react-markdown remark-gfm @uiw/react-md-editor
react-syntax-highlighter
date-fns clsx react-hot-toast
```

## 11. 实施分期

5 个阶段，每阶段独立可验证：

| 阶段 | 内容 | 产出 |
|---|---|---|
| **P1 基础架子** | Vite 脚手架 + Tailwind 深色主题 + 路由 + Layout(Header/Sidebar) + axios+拦截器+token + authStore + 登录/注册页 + 路由守卫 | 能登录注册，骨架页面可切换 |
| **P2 论坛核心** | 版块列表/详情 + 帖子列表/详情/发帖/编辑/删除 + markdown 渲染 + 评论楼中楼(发/展开回复) | 论坛主流程跑通 |
| **P3 互动与通知** | 点赞/收藏/订阅(乐观更新) + 我的收藏/订阅页 + 通知列表/已读 + Header 未读轮询 + 在线心跳 | 互动闭环 + 全局轮询启动 |
| **P4 私信与群聊** | Chat 页布局 + 私信会话列表/发消息/消息轮询 + 群聊创建/成员/消息 + 在线状态显示 | 实时聊天可用（轮询版） |
| **P5 管理与打磨** | Admin 面板(版块 CRUD/角色管理) + 个人资料编辑/改密 + 骨架屏/空状态/错误提示 + 响应式适配 + 生产构建配置 | 完整交付 |

每阶段结束做一次 `npm run build` 验证 + 手动点测关键流程。

## 12. 后端 API 端点对照

前端 10 个 API 模块对接后端全部端点（见 `internal/router/router.go`）：

| 前端模块 | 后端端点 |
|---|---|
| auth.ts | `POST /api/register` `POST /api/login` `POST /api/auth/logout` |
| user.ts | `GET /api/profile` `PUT /api/profile` `PUT /api/password` `GET /api/users/:id/online` `PUT /api/role` |
| category.ts | `GET /api/categories` `GET /api/categories/:id` `PUT /api/categories` `PUT /api/categories/:id` `DELETE /api/categories/:id` |
| post.ts | `GET /api/posts` `GET /api/posts/:id` `POST /api/posts` `PUT /api/posts/:id` `DELETE /api/posts/:id` `GET /api/categories/:id/posts` `PUT /api/posts/:id/status` |
| comment.ts | `POST /api/comments` `DELETE /api/comments/:id` `GET /api/posts/:id/comments` `GET /api/comments/:id/replies` |
| interaction.ts | 点赞/收藏/订阅全部端点 + `GET /api/me/favorites` `GET /api/me/subscriptions/posts` |
| notification.ts | `GET /api/notifications/unread` `GET /api/notifications/unread/count` `PUT /api/notifications/:id/read` `PUT /api/notifications/read-all` |
| conversation.ts | `POST /api/conversations` `POST /api/conversations/messages` `GET /api/conversations` `GET /api/conversations/unread` `POST /api/conversations/sync-unread` `POST /api/conversations/:id/messages` `GET /api/conversations/:id/messages` `PUT /api/conversations/:id/read` |
| chat.ts | `GET /api/chat/my-groups` `GET /api/chat/group-unread` `POST /api/chat/groups` `PUT /api/chat/groups/:id` `DELETE /api/chat/groups/:id` `POST /api/chat/groups/:id/members` `DELETE /api/chat/groups/:id/members/:user_id` `GET /api/chat/groups/:id/members` `POST /api/chat/groups/:id/messages` `GET /api/chat/groups/:id/messages` |
| presence.ts | `POST /api/presence/heartbeat` `GET /api/presence/online/:user_id` |
