# SaaS Starter

[English](README.en.md)

这是一个基于 Next.js 与 Go 的 SaaS 应用基础框架。系统支持部署级
`organization`（组织版）和 `individual`（个人版）两种产品模式，同时始终使用
Workspace 作为统一、安全的数据归属边界。

## 技术栈

- 前端：Next.js App Router、React、TypeScript、Tailwind CSS。
- 后端：Go、Gin、pgx、sqlc、Goose。
- 数据服务：PostgreSQL、Redis、MinIO/S3。
- 网关：Caddy，负责 HTTPS 和反向代理。
- 部署：Docker Compose、本机 PowerShell 发布脚本。

## 本机开发

### 热更新调试模式

日常开发推荐使用：

```powershell
./deploy/scripts/test-env-up.ps1 -RebuildBackend
```

该命令会在后台启动完整测试环境并执行健康检查。首次运行会构建一次包含 Air 的
Go 开发镜像。之后直接执行：

```powershell
./deploy/scripts/test-env-up.ps1
```

- 修改 Next.js、React、Tailwind 文件后浏览器自动快速刷新。
- 修改 Go 文件后 Air 自动重新编译并重启 API 或 Worker。
- PostgreSQL、Redis 和 MinIO 数据卷持续保留。
- 前端地址为 `http://localhost:3000`，API 为 `http://localhost:8080`。

关闭完整测试环境：

```powershell
./deploy/scripts/test-env-down.ps1
```

需要在当前终端查看 Next.js 实时输出时，仍可使用
`./deploy/scripts/local-dev.ps1`。

### 完整容器模式

1. 创建本机环境文件：

```powershell
Copy-Item .env.example .env
```

2. 修改 `.env` 中的数据库密码、JWT 密钥和 MinIO 密码。

3. 构建并启动基础设施和应用：

```powershell
./deploy/scripts/local-up.ps1
```

脚本会串行构建 API、Worker 和 Web 镜像，再启动 Compose。这样可以规避 Windows 下
Docker Desktop 在包含中文的工作路径中并行构建时可能出现的 BuildKit 编码问题。

镜像已经构建完成时，可以快速启动：

```powershell
./deploy/scripts/local-up.ps1 -SkipBuild
```

4. 访问应用：

- Web：`https://localhost`，本机证书首次访问时浏览器可能提示确认
- API：`http://localhost:8080/api/v1`
- API 健康检查：`http://localhost:8080/health/ready`

配置的 `SAAS_MODE` 必须与数据库 `system_settings` 表中的模式一致。新数据库会根据
环境变量自动初始化；已有系统必须通过模式切换脚本转换，不能直接修改环境变量。

## 目录结构

- `apps/web`：Next.js 前端、页面及内部 UI 组件。
- `apps/api`：Go API、领域服务和异步 Worker。
- `db/migrations`：Goose PostgreSQL 数据库迁移。
- `db/queries`：sqlc 查询定义。
- `deploy`：Caddy、Compose、环境示例和发布脚本。
- `.github/workflows`：持续集成检查。

## 开发检查

```powershell
pnpm install
pnpm --filter web lint
pnpm --filter web build
docker run --rm -e GOPROXY=https://proxy.golang.org,direct `
  -v "${PWD}/apps/api:/src" -w /src golang:1.26.4-alpine `
  sh -c "go vet ./... && go test ./..."
```

## 产品模式

产品模式是部署级配置：

- `organization`：组织、成员邀请、角色权限和 Workspace 切换。
- `individual`：每个用户拥有唯一的个人 Workspace，不显示组织功能。

切换模式时必须先执行预检，再执行事务迁移：

```powershell
./deploy/scripts/switch-mode.ps1 -Target individual -DryRun -EnvFile .env
./deploy/scripts/switch-mode.ps1 -Target individual -Apply -EnvFile .env
```

切换脚本会备份 PostgreSQL、检查所有权冲突和待处理邀请、保留 Workspace ID、更新
数据库模式标记并重启应用。

## 生产部署注意事项

- 部署前必须替换所有示例密码和密钥。
- 正确设置 `APP_URL`、`APP_DOMAIN`、`NEXT_PUBLIC_API_URL`。
- 生产环境设置 `COOKIE_SECURE=true` 和 `GIN_MODE=release`。
- 配置 `RESEND_API_KEY` 和 `RESEND_FROM` 以发送邀请及密码重置邮件。
- 未配置 Resend 时，Worker 只会在开发日志中输出链接。
- PostgreSQL、Redis 和 MinIO 不应暴露到公网，只开放 SSH 和 Caddy 的端口。

## 中文文档

- [系统架构](docs/architecture.zh-CN.md)
- [详细技术栈选用方案](docs/technology-stack.zh-CN.md)
- [开发与部署](docs/deployment.zh-CN.md)
- [产品模式与安全切换](docs/product-modes.zh-CN.md)

## 许可证

本项目采用 [MIT 许可证](LICENSE)，允许个人及商业使用、修改和分发。
