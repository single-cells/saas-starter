param(
    [Parameter(Mandatory = $true)]
    [ValidateSet("organization", "individual")]
    [string]$Target,
    [switch]$DryRun,
    [switch]$Apply,
    [string]$EnvFile = ".env"
)

$ErrorActionPreference = "Stop"
if (($DryRun -and $Apply) -or (-not $DryRun -and -not $Apply)) {
    throw "Specify exactly one of -DryRun or -Apply."
}
if (-not (Test-Path -LiteralPath $EnvFile)) {
    throw "Environment file not found: $EnvFile"
}

function Invoke-Psql([string]$Sql) {
    $Sql | docker compose --env-file $EnvFile exec -T postgres `
        psql -v ON_ERROR_STOP=1 -U ((Get-Content $EnvFile | Select-String '^POSTGRES_USER=').Line.Split('=', 2)[1]) `
        -d ((Get-Content $EnvFile | Select-String '^POSTGRES_DB=').Line.Split('=', 2)[1])
    if ($LASTEXITCODE -ne 0) { throw "Database command failed." }
}

$current = (docker compose --env-file $EnvFile exec -T postgres `
    psql -At -U ((Get-Content $EnvFile | Select-String '^POSTGRES_USER=').Line.Split('=', 2)[1]) `
    -d ((Get-Content $EnvFile | Select-String '^POSTGRES_DB=').Line.Split('=', 2)[1]) `
    -c "SELECT value FROM system_settings WHERE key='saas_mode';").Trim()

if ($current -eq $Target) {
    Write-Host "Database is already in $Target mode."
    exit 0
}

if ($Target -eq "individual") {
    $checks = @"
SELECT 'workspace_without_exactly_one_owner', count(*) FROM (
  SELECT w.id FROM workspaces w
  LEFT JOIN memberships m ON m.workspace_id=w.id AND m.active AND m.role='owner'
  WHERE w.type='organization' GROUP BY w.id HAVING count(m.id) <> 1
) x;
SELECT 'owner_with_multiple_workspaces', count(*) FROM (
  SELECT m.user_id FROM memberships m JOIN workspaces w ON w.id=m.workspace_id
  WHERE w.type='organization' AND m.active AND m.role='owner'
  GROUP BY m.user_id HAVING count(*) > 1
) x;
SELECT 'pending_invitations', count(*) FROM invitations
WHERE accepted_at IS NULL AND disabled_at IS NULL AND expires_at > now();
"@
    Write-Host "Preflight checks:"
    Invoke-Psql $checks
    if ($DryRun) { Write-Host "Dry run complete. Resolve any non-zero result before applying."; exit 0 }

    $migration = @"
BEGIN;
LOCK TABLE workspaces, memberships, invitations IN SHARE ROW EXCLUSIVE MODE;
DO `$`$
BEGIN
  IF EXISTS (
    SELECT 1 FROM workspaces w LEFT JOIN memberships m
      ON m.workspace_id=w.id AND m.active AND m.role='owner'
    WHERE w.type='organization' GROUP BY w.id HAVING count(m.id) <> 1
  ) THEN RAISE EXCEPTION 'each organization must have exactly one active owner'; END IF;
  IF EXISTS (
    SELECT 1 FROM memberships m JOIN workspaces w ON w.id=m.workspace_id
    WHERE w.type='organization' AND m.active AND m.role='owner'
    GROUP BY m.user_id HAVING count(*) > 1
  ) THEN RAISE EXCEPTION 'an owner cannot own multiple workspaces in individual mode'; END IF;
  IF EXISTS (
    SELECT 1 FROM invitations WHERE accepted_at IS NULL AND disabled_at IS NULL AND expires_at > now()
  ) THEN RAISE EXCEPTION 'pending invitations must be resolved'; END IF;
END `$`$;
UPDATE memberships SET active=false,updated_at=now()
WHERE role <> 'owner' AND workspace_id IN (SELECT id FROM workspaces WHERE type='organization');
UPDATE invitations SET disabled_at=now()
WHERE disabled_at IS NULL AND workspace_id IN (SELECT id FROM workspaces WHERE type='organization');
UPDATE workspaces SET type='personal',updated_at=now() WHERE type='organization';
UPDATE system_settings SET value='individual',updated_at=now() WHERE key='saas_mode';
COMMIT;
"@
} else {
    if ($DryRun) {
        Invoke-Psql "SELECT 'personal_workspaces_to_convert', count(*) FROM workspaces WHERE type='personal';"
        Write-Host "Dry run complete."
        exit 0
    }
    $migration = @"
BEGIN;
LOCK TABLE workspaces, memberships IN SHARE ROW EXCLUSIVE MODE;
UPDATE workspaces SET type='organization',updated_at=now() WHERE type='personal';
UPDATE memberships m SET active=true,role='owner',updated_at=now()
FROM workspaces w WHERE w.id=m.workspace_id AND w.owner_user_id=m.user_id;
UPDATE system_settings SET value='organization',updated_at=now() WHERE key='saas_mode';
COMMIT;
"@
}

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$backup = "backup-before-mode-switch-$timestamp.sql"
docker compose --env-file $EnvFile exec -T postgres pg_dump `
    -U ((Get-Content $EnvFile | Select-String '^POSTGRES_USER=').Line.Split('=', 2)[1]) `
    -d ((Get-Content $EnvFile | Select-String '^POSTGRES_DB=').Line.Split('=', 2)[1]) `
    --clean --if-exists | Set-Content -Encoding utf8 $backup
if ($LASTEXITCODE -ne 0) { throw "Database backup failed." }

Invoke-Psql $migration
$content = Get-Content -LiteralPath $EnvFile -Raw
$content = [regex]::Replace($content, '(?m)^SAAS_MODE=.*$', "SAAS_MODE=$Target")
Set-Content -LiteralPath $EnvFile -Value $content -Encoding utf8
docker compose --env-file $EnvFile up -d --no-deps api web worker
docker compose --env-file $EnvFile exec -T api wget -qO- http://localhost:8080/health/ready
if ($LASTEXITCODE -ne 0) {
    throw "Mode changed but health check failed. Restore from $backup before retrying."
}
Write-Host "Mode switched to $Target. Backup: $backup"

