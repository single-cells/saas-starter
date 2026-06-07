# 技术栈选用方案

## 1. 版本策略

本文版本于 **2026 年 6 月 7 日** 查询 npm Registry、Go Module Proxy 和 Docker Hub
后更新。

项目默认遵循以下规则：

1. 新引入依赖前查询当日最新稳定版本，不使用 alpha、beta、RC。
2. 将确认后的具体版本写入清单和锁文件，不在生产构建中使用漂移的 `latest`。
3. 最新版本发生 peer dependency 冲突时，使用“最新兼容稳定版”并记录原因。
4. 每次升级必须通过 lint、类型检查、单元测试、生产构建、迁移和容器启动验证。
5. `pnpm-lock.yaml`、`go.mod`、`go.sum` 必须提交到 Git。

仓库通过 `.github/dependabot.yml` 每周检查 npm、Go Modules、GitHub Actions 和 Docker
更新。Dependabot 只负责创建升级 PR，不自动合并；仍需经过完整 CI 和迁移验证。

当前唯一已知兼容例外是 ESLint：ESLint 最新版为 10.4.1，但 Next.js 16.2.7 间接使用的
最新版 `eslint-plugin-react` 7.37.5 只声明支持 ESLint 9，因此项目固定使用最新兼容版
ESLint 9.39.4。

## 2. 运行时和基础工具

| 技术 | 固定版本 | 用途 |
| --- | --- | --- |
| Node.js | 26.3.0，`node:26.3.0-alpine3.23` | Next.js 构建和运行 |
| pnpm | 11.5.2 | Monorepo 和前端依赖管理 |
| TypeScript | 6.0.3 | 前端静态类型 |
| Go | 1.26.4，模块声明 1.26 | API、Worker 和测试 |
| Air | 1.65.3 | Go API 和 Worker 本地热重载 |
| Alpine Linux | 3.23.4 | Go 最终运行镜像 |
| PowerShell | 开发机当前稳定版 | 本机构建、上传和模式切换 |
| POSIX Shell | Linux `/bin/sh` | 服务器部署 |
| Git | 当前稳定版 | 版本管理 |

## 3. 前端技术栈

### 3.1 框架

| 依赖 | 版本 | 用途 |
| --- | --- | --- |
| `next` | 16.2.7 | App Router、布局、路由、Turbopack、standalone 构建 |
| `react` | 19.2.7 | 页面和交互组件 |
| `react-dom` | 19.2.7 | 浏览器渲染 |
| `typescript` | 6.0.3 | TS/TSX 类型检查 |

Next.js 负责 Web 层，不直接访问数据库。Go API 始终是认证、租户隔离和业务权限的最终
边界。

### 3.2 UI 和样式

| 依赖 | 版本 | 用途 |
| --- | --- | --- |
| `tailwindcss` | 4.3.0 | 原子化样式和设计变量 |
| `@tailwindcss/postcss` | 4.3.0 | Tailwind PostCSS 插件 |
| `shadcn` | 4.10.0 | shadcn CLI 和组件规范 |
| `@radix-ui/react-slot` | 1.2.5 | shadcn Button 的组合能力 |
| `class-variance-authority` | 0.7.1 | 组件 Variant 管理 |
| `clsx` | 2.1.1 | 条件 class 拼接 |
| `tailwind-merge` | 3.6.0 | 合并冲突的 Tailwind class |
| `tw-animate-css` | 1.4.0 | shadcn 动画工具 |
| `lucide-react` | 1.17.0 | 业务和导航图标 |
| `react-icons` | 5.6.0 | 品牌和补充图标 |

shadcn 不是传统黑盒组件包。`components.json` 记录生成规则，实际 Button、Input、Card、
Label 等组件源码保存在 `apps/web/src/components/ui`，可以直接审查和修改。

### 3.3 状态、表单和校验

| 依赖 | 版本 | 用途 |
| --- | --- | --- |
| `zustand` | 5.0.14 | 前端会话和轻量全局状态 |
| `react-hook-form` | 7.77.0 | 表单状态、提交状态和字段注册 |
| `zod` | 4.4.3 | 前端输入 Schema 和类型推导 |
| `@hookform/resolvers` | 5.4.0 | 连接 React Hook Form 与 Zod |

当前登录表单已使用 React Hook Form 和 Zod；Access Token 状态由 Zustand 管理，并兼容
现有 localStorage 持久化。后续新增表单默认沿用同一组合。

### 3.4 前端质量工具

| 依赖 | 版本 | 用途 |
| --- | --- | --- |
| `eslint` | 9.39.4 | 最新兼容静态检查版本 |
| `eslint-config-next` | 16.2.7 | Next.js 原生 Flat Config |
| `@types/node` | 25.9.2 | Node.js 类型 |
| `@types/react` | 19.2.17 | React 类型 |
| `@types/react-dom` | 19.2.3 | React DOM 类型 |

当前未引入 TanStack Query、Playwright 和组件测试库。需要缓存复杂服务端状态时优先评估
TanStack Query；关键用户流程需要补充 Playwright E2E。

## 4. Go 后端直接依赖

| 模块 | 版本 | 用途 |
| --- | --- | --- |
| `github.com/gin-gonic/gin` | 1.12.0 | REST 路由、中间件和 JSON |
| `github.com/golang-jwt/jwt/v5` | 5.3.1 | Access Token 创建和验证 |
| `github.com/google/uuid` | 1.6.0 | UUID 和请求 ID |
| `github.com/jackc/pgx/v5` | 5.10.0 | PostgreSQL 驱动、连接池和事务 |
| `github.com/pressly/goose/v3` | 3.27.1 | 数据库迁移 |
| `github.com/redis/go-redis/v9` | 9.20.0 | Redis 和邮件任务队列 |
| `github.com/resend/resend-go/v2` | 2.28.0 | Resend 邮件 API |
| `golang.org/x/crypto` | 0.52.0 | Argon2id 密码哈希 |

API 使用 `/api/v1`，提供存活和就绪健康检查。数据库访问选择 pgx 而不是 ORM，以便明确
审查所有 `workspace_id` 查询。

sqlc 配置已保留，但生成代码尚未全面替换手写 pgx SQL。正式扩大业务模块前应固定 sqlc
CLI 版本并加入 CI。

## 5. 认证方案

### 5.1 当前本地认证

- 邮箱密码注册和登录。
- Argon2id 密码哈希。
- 短期 JWT Access Token。
- HttpOnly Refresh Token Cookie。
- Refresh Token 数据库存储、轮换和撤销。
- 邀请和密码重置 Token 只保存 SHA-256 摘要。

### 5.2 OAuth 扩展边界

后端定义 `OAuthProvider` 接口：

- `Name()`：Provider 唯一名称。
- `AuthorizationURL()`：创建授权地址。
- `Exchange()`：使用授权码换取标准化 Identity。

`oauth_identities` 表保存用户和外部 Provider 账号的映射；`oauth_states` 保存一次性授权
状态。当前 Registry 未注册实际 Provider，因此 `/auth/oauth/providers` 返回空列表。

未来接入 Google、GitHub、Microsoft 等 OAuth/OIDC 时：

1. 实现 `OAuthProvider`。
2. 启动时注册 Provider。
3. 完成 state、PKCE、回调和账号绑定流程。
4. 复用现有 User、Workspace、Membership 和 Session 模型。

禁止为每个 OAuth Provider 建立独立用户体系。

## 6. 邮件方案：Resend

邮件由 API、Redis、Worker 和 Resend 组成：

1. API 创建邀请或密码重置 Token。
2. API 把邮件任务写入 Redis List `jobs:email`。
3. Worker 使用 `BRPOP` 消费。
4. Worker 调用 Resend Go SDK 发送 HTML 和纯文本邮件。

| 配置 | 说明 |
| --- | --- |
| `RESEND_API_KEY` | Resend API Key |
| `RESEND_FROM` | 已验证域名的发件人 |
| `APP_URL` | 邮件安全链接的 Web 根地址 |

未配置 `RESEND_API_KEY` 时只在开发日志输出链接。生产环境必须配置 Resend，并验证发信
域名的 SPF、DKIM 和 DMARC。

当前 Redis List 是轻量队列。后续应增加最大重试次数、退避、死信队列、消息幂等和
Resend Webhook，用于记录 delivered、bounced、complained 等状态。

## 7. 支付方案

### 7.1 Provider 边界

后端定义 `payment.Provider` 接口，目前注册 `MockProvider`。BillingAccount 始终绑定
Workspace，因此组织订阅和个人订阅共用同一支付边界。

数据库新增 `payment_transactions`，保存：

- Workspace 和 BillingAccount。
- Provider 与 Provider Reference。
- 套餐、金额、币种。
- pending、succeeded、failed、cancelled、refunded 状态。
- 完成时间和扩展 Metadata。

### 7.2 Mock 支付

当前预置：

- 免费版和专业版套餐接口。
- 创建 Mock Checkout。
- 模拟完成支付。
- 支付成功后更新 BillingAccount 套餐。
- 前端“订阅与支付”页面及交易记录。

Mock 支付只能用于开发、演示和自动化测试，不能用于真实收款。

### 7.3 接入真实支付

接入 Stripe、微信支付或支付宝时应新增 Provider 实现，不修改业务层 BillingAccount
模型。真实支付必须增加：

- 服务端签名验证。
- Webhook 幂等。
- 金额、币种和订单状态复核。
- 退款和取消。
- 订阅续费、宽限期和失败重试。
- 财务审计与对账。

## 8. 数据服务和容器镜像

| 服务 | 固定镜像 | 用途 |
| --- | --- | --- |
| PostgreSQL | `postgres:18.3-alpine3.23` | 核心业务和认证数据 |
| Redis | `redis:8.6.4-alpine3.23` | 邮件队列及后续缓存/限流 |
| MinIO | `minio/minio:RELEASE.2025-09-07T16-13-09Z` | 本机 S3 兼容存储 |
| Caddy | `caddy:2.11.4-alpine` | TLS、HTTP/3、压缩和反向代理 |

MinIO 已部署，但应用层尚未引入 S3 SDK。后续文件上传建议使用 AWS SDK for Go v2，
以兼容 AWS S3、MinIO 和其他 S3 兼容服务。

PostgreSQL 大版本升级不能直接复用旧数据目录。由 PostgreSQL 17 升级到 18 时必须使用
逻辑备份恢复或 `pg_upgrade`，不能直接让 18 容器挂载 17 的数据卷。

PostgreSQL 18 官方镜像的数据卷挂载点为 `/var/lib/postgresql`，不再使用旧版常见的
`/var/lib/postgresql/data`。

## 9. Go 间接依赖

以下模块由直接依赖自动引入，业务代码不应直接导入：

| 模块 | 版本 |
| --- | --- |
| `github.com/bytedance/gopkg` | 0.1.3 |
| `github.com/bytedance/sonic` | 1.15.0 |
| `github.com/bytedance/sonic/loader` | 0.5.0 |
| `github.com/cespare/xxhash/v2` | 2.3.0 |
| `github.com/cloudwego/base64x` | 0.1.6 |
| `github.com/gabriel-vasile/mimetype` | 1.4.12 |
| `github.com/gin-contrib/sse` | 1.1.0 |
| `github.com/go-playground/locales` | 0.14.1 |
| `github.com/go-playground/universal-translator` | 0.18.1 |
| `github.com/go-playground/validator/v10` | 10.30.1 |
| `github.com/goccy/go-json` | 0.10.5 |
| `github.com/goccy/go-yaml` | 1.19.2 |
| `github.com/jackc/pgpassfile` | 1.0.0 |
| `github.com/jackc/pgservicefile` | 2024-06-06 提交版本 |
| `github.com/jackc/puddle/v2` | 2.2.2 |
| `github.com/json-iterator/go` | 1.1.12 |
| `github.com/klauspost/cpuid/v2` | 2.3.0 |
| `github.com/leodido/go-urn` | 1.4.0 |
| `github.com/mattn/go-isatty` | 0.0.21 |
| `github.com/mfridman/interpolate` | 0.0.2 |
| `github.com/modern-go/concurrent` | 2018-03-06 提交版本 |
| `github.com/modern-go/reflect2` | 1.0.2 |
| `github.com/pelletier/go-toml/v2` | 2.2.4 |
| `github.com/quic-go/qpack` | 0.6.0 |
| `github.com/quic-go/quic-go` | 0.59.0 |
| `github.com/sethvargo/go-retry` | 0.3.0 |
| `github.com/twitchyliquid64/golang-asm` | 0.15.1 |
| `github.com/ugorji/go/codec` | 1.3.1 |
| `go.mongodb.org/mongo-driver/v2` | 2.5.0 |
| `go.uber.org/atomic` | 1.11.0 |
| `go.uber.org/multierr` | 1.11.0 |
| `golang.org/x/arch` | 0.22.0 |
| `golang.org/x/net` | 0.54.0 |
| `golang.org/x/sync` | 0.20.0 |
| `golang.org/x/sys` | 0.45.0 |
| `golang.org/x/text` | 0.37.0 |
| `google.golang.org/protobuf` | 1.36.11 |

前端全部间接依赖由 `pnpm-lock.yaml` 锁定。源码如需直接导入某个间接包，必须先把它提升
为 `package.json` 直接依赖并在本文记录用途。

## 10. CI/CD

GitHub Actions 使用：

- `actions/checkout@v4`
- `pnpm/action-setup@v4`，安装 pnpm 11.5.2
- `actions/setup-node@v4`，安装 Node.js 26
- `actions/setup-go@v5`，安装 Go 1.26.4

CI 执行两种 SaaS 模式的前端 lint 和构建，以及 Go 格式、`go vet` 和单元测试。服务器
部署仍由本机 PowerShell 构建 Linux 镜像、`docker save`、SCP 上传和 SSH 更新。

## 11. 当前仍未完整接入

| 能力 | 状态 | 下一步 |
| --- | --- | --- |
| OpenAPI | 尚未生成规范 | 选定工具并在 CI 校验 |
| sqlc | 已配置，未全面生成使用 | 固定 CLI 版本并迁移稳定查询 |
| S3 上传 | MinIO 已部署，应用未接 SDK | 引入 AWS SDK for Go v2 |
| OAuth Provider | 接口和表已完成，未注册真实 Provider | 接入 Google/GitHub 并实现 PKCE |
| Resend Webhook | 发送已接入，投递回调未接入 | 增加投递状态与退信处理 |
| 真实支付 | Provider 和 Mock 已完成 | 按市场接入真实支付 Provider |
| 审计写入 | 已建表，尚未统一覆盖 | 建立审计服务 |
| E2E 测试 | 尚未引入 | 增加 Playwright |
| 可观测性 | 健康检查和基础日志 | 增加指标、追踪和错误聚合 |
