param(
    [string]$EnvFile = ".env",
    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
Set-Location $root

if (-not (Test-Path -LiteralPath $EnvFile)) {
    throw "未找到环境文件 $EnvFile。请先执行：Copy-Item .env.example .env"
}

$settings = @{}
Get-Content -LiteralPath $EnvFile | ForEach-Object {
    if ($_ -match '^\s*([^#][^=]*)=(.*)$') {
        $settings[$matches[1].Trim()] = $matches[2].Trim()
    }
}

$goProxy = $settings["GOPROXY"]
if (-not $goProxy) { $goProxy = "https://proxy.golang.org,direct" }
$npmRegistry = $settings["NPM_REGISTRY"]
if (-not $npmRegistry) { $npmRegistry = "https://registry.npmjs.org" }
$apiUrl = $settings["NEXT_PUBLIC_API_URL"]
if (-not $apiUrl) { $apiUrl = "http://localhost:8080" }

if (-not $SkipBuild) {
    Write-Host "正在构建 Go API 镜像..."
    docker build --build-arg "GOPROXY=$goProxy" -f apps/api/Dockerfile -t saas-api:local .
    if ($LASTEXITCODE -ne 0) { throw "API 镜像构建失败。" }

    Write-Host "正在构建 Go Worker 镜像..."
    docker build --build-arg "GOPROXY=$goProxy" -f apps/api/worker.Dockerfile -t saas-worker:local .
    if ($LASTEXITCODE -ne 0) { throw "Worker 镜像构建失败。" }

    Write-Host "正在构建 Next.js Web 镜像..."
    docker build `
        --build-arg "NPM_REGISTRY=$npmRegistry" `
        --build-arg "NEXT_PUBLIC_API_URL=$apiUrl" `
        -f apps/web/Dockerfile -t saas-web:local .
    if ($LASTEXITCODE -ne 0) { throw "Web 镜像构建失败。" }
}

docker compose --env-file $EnvFile up -d --no-build
if ($LASTEXITCODE -ne 0) { throw "Docker Compose 启动失败。" }

docker compose --env-file $EnvFile ps
Write-Host "本地环境已启动：https://localhost"

