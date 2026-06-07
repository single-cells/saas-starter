param(
    [string]$EnvFile = ".env",
    [switch]$RebuildBackend
)

$ErrorActionPreference = "Stop"
$localDev = Join-Path $PSScriptRoot "local-dev.ps1"

& $localDev `
    -EnvFile $EnvFile `
    -RebuildBackend:$RebuildBackend `
    -Background
