param(
    [string]$EnvFile = ".env"
)

$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
Set-Location $root

docker compose --env-file $EnvFile -f compose.yaml -f compose.dev.yaml stop api worker
Write-Host "开发模式 API 和 Worker 已停止。PostgreSQL、Redis、MinIO 数据服务保持运行。"

