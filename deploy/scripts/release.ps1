param(
    [Parameter(Mandatory = $true)]
    [ValidateSet("staging", "production")]
    [string]$Environment,
    [Parameter(Mandatory = $true)]
    [string]$Version,
    [Parameter(Mandatory = $true)]
    [string]$Server,
    [string]$RemotePath = "/opt/saas",
    [string]$Platform = "linux/amd64"
)

$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
Set-Location $root

if (git status --porcelain) {
    throw "Git working tree must be clean before release."
}

corepack pnpm install --frozen-lockfile
corepack pnpm --filter web build
docker buildx build --platform $Platform -f apps/api/Dockerfile -t "saas-api:$Version" --load .
docker buildx build --platform $Platform -f apps/api/worker.Dockerfile -t "saas-worker:$Version" --load .
docker buildx build --platform $Platform -f apps/web/Dockerfile `
    --build-arg "NEXT_PUBLIC_API_URL=https://$Environment.example.com" `
    -t "saas-web:$Version" --load .

$artifact = "saas-$Version.tar"
docker save -o $artifact "saas-api:$Version" "saas-worker:$Version" "saas-web:$Version"
$hash = (Get-FileHash -Algorithm SHA256 $artifact).Hash.ToLowerInvariant()
"$hash  $artifact" | Set-Content "$artifact.sha256" -Encoding ascii

scp $artifact "$artifact.sha256" "${Server}:${RemotePath}/releases/"
ssh $Server "cd $RemotePath && ./deploy/scripts/deploy-server.sh '$Environment' '$Version' '$artifact'"
Write-Host "Released $Version to $Environment."
