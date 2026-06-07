# 开发与部署

## 本机热更新开发

首次启动：

```powershell
Copy-Item .env.example .env
./deploy/scripts/test-env-up.ps1 -RebuildBackend
```

后续启动：

```powershell
./deploy/scripts/test-env-up.ps1
```

脚本会后台运行 Next.js，并在前端和 API 均通过健康检查后退出。关闭环境：

```powershell
./deploy/scripts/test-env-down.ps1
```

开发模式的数据流：

- Next.js 在 Windows 本机运行，使用 Fast Refresh。
- Go API 和 Worker 在 Docker 中运行，Air 轮询挂载源码并自动重编译。
- PostgreSQL、Redis、MinIO 在 Docker 中长期运行。
- 前端访问 `http://localhost:3000`，直接调用 `http://localhost:8080`。
- 不启动 Caddy，避免本地证书和反向代理影响调试。

只有以下变化需要重新执行 `-RebuildBackend`：

- 修改 `apps/api/go.mod` 或 `go.sum`。
- 修改 `apps/api/dev.Dockerfile`。
- 升级 Go 或 Air 版本。

普通 `.go`、`.tsx`、`.ts` 和 CSS 修改不需要重新构建镜像。

## 完整容器启动

```powershell
Copy-Item .env.example .env
./deploy/scripts/local-up.ps1
```

首次启动时 API 会自动执行 Goose 数据库迁移，并把 `SAAS_MODE` 写入数据库。

如果镜像已经构建完成：

```powershell
./deploy/scripts/local-up.ps1 -SkipBuild
```

停止服务但保留数据：

```powershell
docker compose down
```

彻底删除本机数据卷：

```powershell
docker compose down -v
```

该命令会永久删除本机数据库、Redis 和 MinIO 数据，执行前必须确认。

## 环境配置

- 本机环境使用 `.env`。
- 测试环境参考 `deploy/env/staging.env.example`。
- 生产环境参考 `deploy/env/production.env.example`。
- 环境文件包含密钥，不得提交到 Git。

## 本机构建并发布

发布脚本会检查 Git 工作区、执行前端构建、构建 Linux 镜像、导出镜像归档、生成
SHA-256 校验值、通过 SCP 上传并调用服务器部署脚本。

```powershell
./deploy/scripts/release.ps1 `
  -Environment staging `
  -Version 1.0.0 `
  -Server user@example.com
```

发布前需完成：

1. 在服务器创建部署目录，例如 `/opt/saas`。
2. 将仓库部署配置和对应环境文件放入该目录。
3. 确保本机可通过 SSH 密钥登录服务器。
4. 将脚本中的示例前端域名替换为真实域名。

## 服务器更新流程

服务器脚本依次执行：

1. 校验镜像归档 SHA-256。
2. 使用 `docker load` 导入镜像。
3. 备份 PostgreSQL。
4. 更新 API、Worker 和 Web 服务。
5. 等待 API 健康检查通过。

数据库迁移由 API 启动时执行。所有迁移必须保持向后兼容，避免应用回滚后无法读取数据库。
