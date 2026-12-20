# 绫音交流论坛：不变量、属性测试与反例记录

日期：2026-12-12
环境：Windows 11 + Go 1.27.4 + MySQL 8.0（Docker，端口 3307）+ Redis 7；另在 Ubuntu 24.04 + systemd 容器中验证了一键安装。

> 说明：属性测试能找出反例或给出高置信度，**不是全称证明**。
> 本文把每条隐性不变量写成可执行的性质，跑随机/边界输入；通过表示“本轮生成域内无反例”，
> 不通过则把反例作为 bug 修掉并重跑。真正的全称证明需要 TLA+/Coq 级建模，不在本次范围。

## 1. 形式化清单与结果

| ID | 不变量（形式化） | 实现位置 | 验证 | 结果 |
|---|---|---|---|---|
| I1 鉴权角色 | ∀ token(claim role=r)，∀ 数据库用户 role=r_db：请求上下文 role = r_db；`allow(min) ⇔ r_db ≥ min`。降级立即生效。 | `internal/middleware/auth.go` | Go 属性测试 `TestAuthEffectiveRoleComesFromDB`（60 组随机 r/r_db）；API 场景（升/降权后旧 token） | 通过 |
| I2 邮箱注册 | ∀ 普通用户（email 为空）：注册必成功；∀ 非空 email：同一 email 不得注册两次。 | `internal/model/user.go`、`pkg/db/user_index.go` | 5 个随机空邮箱用户注册；E2E 注册 | 通过 |
| I3 版块部分更新 | ∀ 更新请求 req：未出现的字段保持原值；出现的字段被更新。 | `internal/handler/category_handler.go` | API：只改描述/只改排序；断言名称、描述、排序保持 | 通过 |
| I4 上传大小 | ∀ 文件大小 s、上限 M：s > M ⇒ 拒绝；s ≤ M 且图片合法 ⇒ 接受。 | `internal/handler/user_handler.go` | API：5MB+1 拒绝、1×1 PNG 接受 | 通过 |
| I5 静态资源 | ∀ 请求路径 p：不得读出 `web.dir` 之外的文件；p 以 `/api/` 开头 ⇒ JSON 404；非 API 未命中文件 ⇒ 回退 SPA。 | `internal/webui` | Go 属性测试 `TestRandomPathsNeverEscapeOrLeak`（250 条随机路径，含 `..`）；API 场景 | 通过 |
| I6 备份 | ∀ DSN：解析出的 user/pass/host/port/db 与构造值一致；∀ 备份名 n：`Path(n)` 成功 ⇒ 路径在备份目录内且 basename 不变；∀ 数量 n、保留 k：清理后文件数 ≤ k。 | `internal/service/backup_service.go` | Go 属性测试 `TestParseMySQLDSNProperties`、`TestBackupPathProperties`、`TestBackupRetentionProperties` | 通过 |
| I7 作者显示 | 帖子/评论 JSON 的 `author` 等于数据库中对应 `user_id` 的用户；版块 `category` 同理。 | `internal/service/post_service.go`、`comment_service.go` | API：帖子作者、评论作者、版块断言 | 通过 |
| I8 互动幂等 | ∀ n ≥ 1：重复点赞/收藏/订阅 n 次，最终计数为 1、状态为真；取消后为 0/假。 | `internal/service/interaction_service.go` | API：随机 n 次重复调用后读回 | 通过 |
| I9 楼层单调 | 同一帖子内，新建顶层评论的 floor 严格递增。 | `internal/service/comment_service.go` | API：随机 2–6 条评论，断言 floor 严格递增 | 通过 |
| I10 前端刷新 | 仅持有 token 刷新页面：应用拉取 profile 后，角色/头像/管理入口可用；管理员直接访问 `/admin` 不被误重定向。 | `web/src/App.tsx`、`web/src/hooks/useAuth.tsx` | CDP 截图：token-only 打开 `/` 与 `/admin`，管理员名与面板均渲染 | 通过 |
| I11 安装脚本自举 | 在无 MySQL/Redis 的全新 Ubuntu 上执行 `install.sh`：自动装依赖、建库、写配置、注册 systemd、健康检查通过、生成首次备份。 | `deploy/install.sh` | Ubuntu 24.04 + systemd 容器，`install.sh --with-deps` | 通过（见限制） |

## 2. 本轮发现并修复的反例

这些不是“测试通过”，而是曾经被属性/场景实际打出的反例：

1. **空邮箱注册 500**：`users.email` 唯一索引 + 管理员空邮箱 → 第二个空邮箱用户注册失败。
   修复：非唯一索引 + `EnsureUserEmailIndex` 迁移。现 I2 通过。
2. **JWT 旧角色仍生效**：升/降权后旧 token 携带旧 role，降级后仍可操作。
   修复：中间件每请求读数据库角色。现 I1 通过。
3. **版块部分更新丢字段**：只传描述时排序被写成 0；只传排序时描述可能被清空。
   修复：更新请求改指针，服务端读取原值合并。现 I3 通过。
4. **帖子/评论作者显示“匿名”**：模型无 author 字段，服务未填充。
   修复：非 DB 字段 + 批量填充（避免 N+1）。现 I7 通过。
5. **刷新后管理入口失效**：只有 token、user 为空时 `RequireAdmin` 先重定向。
   修复：App 启动先拉 profile，完成前显示 Loading。现 I10 通过。
6. **上传上限未生效**：处理器没有使用配置的 `max_size`。
   修复：`UserHandler` 注入上限并在 `FormFile` 后校验。现 I4 通过。
7. **路径穿越/API 404/SPA 回退**：静态服务边界不完整。
   修复：`webui` 统一处理。现 I5 通过。

## 3. 测试命令与结果

```bash
go test ./...          # 通过（含 5 组随机属性测试）
go vet ./...           # 通过

bash test-run/e2e.sh   # PASS=67 FAIL=0
node test-run/property-e2e.mjs  # PASS=29~35 FAIL=0（评论/点赞重复次数随机，计数随轮次变化）
node test-run/bench.mjs
```

性能基线（本机，100 请求/10 并发，Windows 本机实例 + Docker MySQL）：

```
GET /health                  p50=6.8ms  p95=16.3ms  rps=1232
GET / (SPA)                  p50=3.9ms  p95=4.8ms   rps=2530
GET /api/categories          p50=8.6ms  p95=15.4ms  rps=1037
GET /api/posts/1             p50=27.2ms p95=40.7ms  rps=342
GET /api/posts/1/comments    p50=18.8ms p95=28.8ms  rps=496
```

关于“快 100 倍”：没有可比较的旧基线，也没有声称达成。上面是真实数字；
论坛是 DB-backed CRUD，整体 100x 不现实。本轮做的是可测量的正确性/查询优化：
作者/版块批量加载避免 N+1、索引与非唯一邮箱索引、静态服务边界、
生产构建 `-trimpath`；没有为了数字改语义。

关于“删掉一半代码库”：没有删除任何功能源码。安全可删的是过期构建产物
（旧 `forum.exe`、`forum.exe~`、`bin/forum.exe`、`dump.rdb`、`exp.dll`）和损坏的
`web/node_modules`，它们已移到项目外的 `玩家交流论坛MC-obsolete/`，可人工删除；
源码行数不变，部署包体积不变。

## 4. 限制与未证明项

- 属性测试是随机采样，不是数学证明；`testing/quick` 的字符串生成不覆盖所有
  Unicode/路径编码。I5 仅证明采样域内无泄漏。
- **并发不变量未形式化**：两个并发点赞/两条并发评论的计数与 floor 依赖数据库
  唯一约束/事务；本轮没有做 race/并发属性测试，理论上仍是反例来源。
- I1 用最小接口 `UserLookup` 替换了完整仓库，验证的是中间件逻辑；
  数据库侧仍依赖 `users.id` 主键查询。
- I11 在 Docker 的 Ubuntu 24.04 + systemd 中验证，非真实 VPS。
  测试环境默认安全源返回 502，临时把容器 apt 源换成阿里云镜像后才完成；
  安装脚本本身不修改 apt 源。真实服务器若源不可用，需要先配置镜像。
- 性能数字是本机单实例，受 Windows、Docker MySQL、Redis、日志级别影响；
  不是生产容量承诺。
- 前端 I10 用 CDP 截图验证，未纳入 `go test`；UI 回归依赖 E2E 截图脚本。
