# video-pipe-showcase-gateway

在 **video-pipe** 前的一层反向代理。推荐对外账单走 **`/api/showcase/v1/*`**（video-pipe 专库展示价，不经金额系数）；登录等仍透传上游。旧版 **全局 `PRICE_MULTIPLIER`** 仍可作为兜底。

## 流量

```
aitoken-admin（展示副本） → nginx /api/* → showcase-gateway → video-pipe
```

内部运营台仍建议：`/api/*` → `video-pipe` 直连，避免展示系数污染真实运维。

## 环境变量

| 变量 | 默认 | 说明 |
|------|------|------|
| `UPSTREAM_URL` | `http://127.0.0.1:8080` | video-pipe 地址 |
| `LISTEN_ADDR` | `:8090` | 监听 |
| `PRICE_MULTIPLIER` | `1` | 金额乘数（如 `1.25`） |
| `STRIP_API_PREFIX` | `true` | 转发时去掉 `/api` 前缀（与 yd-moma-admin 的 `/api/admin/*` 一致） |
| `TRANSFORM_ENABLE` | `true` | 关闭则纯透传 |
| `READ_ONLY_MODE` | `false` | `true` 时禁止除 login/public-key 外的写请求 |
| `LOG_REQUESTS` | `false` | 打印访问日志 |

## 会改写的 GET 路径（节选）

- `/admin/billing/*`
- `/admin/chat/wallets`、`billing-logs`、`topup-logs`、`models`
- `/admin/dashboard/overview`
- `/admin/customers/:id/billing`、`credit`、`discount*`
- `/admin/resource-packs`（列表含面值时）

**不改写**：`/admin/tasks`、`providers`、`request-logs` 等（任务量、状态仍用真实数据）。

## 金额字段规则

递归 JSON，键名匹配则乘系数（`tokens`、次数等不动）：

- `*_micro`、`*_cents`、`*_yuan`
- `*price_per_1k*`、`*price_yuan*`
- `cost_cents`、`balance_cents`、`held_cents` 等

响应头增加 `X-Showcase-Price-Multiplier` 便于调试。

## 本地运行

```bash
export UPSTREAM_URL=http://127.0.0.1:8080
export PRICE_MULTIPLIER=1.3
export STRIP_API_PREFIX=true
go run .
```

管理前端构建时仍用 `VITE_API_BASE=/api`，nginx 把 `/api` 指到本网关即可。

## 安全提示

- 展示台账号应独立；建议 `READ_ONLY_MODE=true`。
- 外人若直连 **video-pipe** 仍能看到真实金额，需网络层隔离（展示域名只开放网关）。
- `billing/export` 等非 JSON 导出暂不 rewrite，展示台可隐藏该菜单。

## 测试

```bash
go test ./...
```