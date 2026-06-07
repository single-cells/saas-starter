param(
    [string]$EnvFile = ".env"
)

$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
Set-Location $root

$pidFile = Join-Path $root ".runtime/next-dev.pid"

function Stop-ProcessTree {
    param([int]$ProcessId)

    $processes = Get-CimInstance Win32_Process
    $children = $processes | Where-Object { $_.ParentProcessId -eq $ProcessId }
    foreach ($child in $children) {
        Stop-ProcessTree -ProcessId $child.ProcessId
    }
    Stop-Process -Id $ProcessId -Force -ErrorAction SilentlyContinue
}

if (Test-Path -LiteralPath $pidFile) {
    $frontendPid = Get-Content -LiteralPath $pidFile -ErrorAction SilentlyContinue
    if ($frontendPid) {
        Stop-ProcessTree -ProcessId $frontendPid
    }
    Remove-Item -LiteralPath $pidFile -Force
}

docker compose `
    --env-file $EnvFile `
    -f compose.yaml `
    -f compose.dev.yaml `
    down

if ($LASTEXITCODE -ne 0) {
    throw "测试环境容器停止失败。"
}

Write-Host "测试环境已关闭，数据库数据卷仍然保留。"
