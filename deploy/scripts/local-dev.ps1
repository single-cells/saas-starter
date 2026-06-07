param(
    [string]$EnvFile = ".env",
    [switch]$RebuildBackend,
    [switch]$Background
)

$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
Set-Location $root

if (-not (Test-Path -LiteralPath $EnvFile)) {
    throw "未找到环境文件 $EnvFile。请先执行：Copy-Item .env.example .env"
}

Write-Host "正在停止生产模式的 Web、Caddy、API 和 Worker 容器..."
docker compose --env-file $EnvFile stop caddy web api worker 2>$null

$devImage = "saas-api-dev:local"
$imageExists = $null -ne (docker image inspect $devImage 2>$null)

if ($RebuildBackend -or -not $imageExists) {
    $goProxy = "https://proxy.golang.org,direct"
    $goProxyLine = Get-Content -LiteralPath $EnvFile |
        Where-Object { $_ -match '^\s*GOPROXY=' } |
        Select-Object -First 1

    if ($goProxyLine) {
        $goProxy = ($goProxyLine -split "=", 2)[1].Trim()
    }

    Write-Host "正在构建 Go 热重载开发镜像..."
    docker build `
        --build-arg "GOPROXY=$goProxy" `
        -f apps/api/dev.Dockerfile `
        -t $devImage `
        .
    if ($LASTEXITCODE -ne 0) {
        throw "Go 开发镜像构建失败。"
    }
}

$composeArgs = @(
    "compose",
    "--env-file", $EnvFile,
    "-f", "compose.yaml",
    "-f", "compose.dev.yaml",
    "up", "-d", "--no-build",
    "postgres", "redis", "minio", "api", "worker"
)

docker @composeArgs
if ($LASTEXITCODE -ne 0) {
    throw "开发容器启动失败。"
}

Write-Host ""
Write-Host "后端热重载已启动：http://localhost:8080"
Write-Host "正在启动 Next.js 开发服务器：http://localhost:3000"
Write-Host "按 Ctrl+C 可停止前端；后端和数据服务会继续运行。"
Write-Host ""

if (-not $Background) {
    corepack pnpm@11.5.2 --filter web dev
    exit $LASTEXITCODE
}

$runtimeDir = Join-Path $root ".runtime"
$pidFile = Join-Path $runtimeDir "next-dev.pid"
$stdoutLog = Join-Path $runtimeDir "next-dev.stdout.log"
$stderrLog = Join-Path $runtimeDir "next-dev.stderr.log"
New-Item -ItemType Directory -Path $runtimeDir -Force | Out-Null

if (Test-Path -LiteralPath $pidFile) {
    $existingPid = Get-Content -LiteralPath $pidFile -ErrorAction SilentlyContinue
    if ($existingPid -and (Get-Process -Id $existingPid -ErrorAction SilentlyContinue)) {
        throw "Next.js 开发服务器已在运行，PID: $existingPid"
    }
    Remove-Item -LiteralPath $pidFile -Force
}

Remove-Item -LiteralPath $stdoutLog, $stderrLog -Force -ErrorAction SilentlyContinue
$frontend = Start-Process `
    -FilePath "corepack.cmd" `
    -ArgumentList @("pnpm@11.5.2", "--filter", "web", "dev") `
    -WorkingDirectory $root `
    -WindowStyle Hidden `
    -RedirectStandardOutput $stdoutLog `
    -RedirectStandardError $stderrLog `
    -PassThru
$frontend.Id | Set-Content -LiteralPath $pidFile

function Wait-HttpReady {
    param(
        [string]$Url,
        [int]$TimeoutSeconds = 60
    )

    $deadline = (Get-Date).AddSeconds($TimeoutSeconds)
    while ((Get-Date) -lt $deadline) {
        try {
            $response = Invoke-WebRequest -UseBasicParsing -NoProxy -Uri $Url -TimeoutSec 3
            if ($response.StatusCode -ge 200 -and $response.StatusCode -lt 500) {
                return
            }
        } catch {
            Start-Sleep -Seconds 1
        }
    }
    throw "等待服务超时: $Url"
}

try {
    Wait-HttpReady -Url "http://127.0.0.1:8080/health/ready"
    Wait-HttpReady -Url "http://127.0.0.1:3000/dashboard"
} catch {
    Write-Host "Next.js 标准输出："
    Get-Content -LiteralPath $stdoutLog -Tail 30 -ErrorAction SilentlyContinue
    Write-Host "Next.js 错误输出："
    Get-Content -LiteralPath $stderrLog -Tail 30 -ErrorAction SilentlyContinue
    throw
}

Write-Host ""
Write-Host "测试环境已在后台启动。"
Write-Host "前端：http://localhost:3000"
Write-Host "API：http://localhost:8080"
Write-Host "停止：./deploy/scripts/test-env-down.ps1"
