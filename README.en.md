# SaaS Starter

[简体中文](README.md)

Next.js + Go SaaS starter supporting deployment-level `organization` and
`individual` modes while retaining one workspace-based data boundary.

## Local development

1. Copy `.env.example` to `.env`.
2. Replace the example secrets.
3. Start the infrastructure and applications:

```powershell
docker compose up --build
```

4. Open `http://localhost`. The API is available at
   `http://localhost:8080/api/v1`.

The configured `SAAS_MODE` must match the value stored in `system_settings`.
For an existing installation, use `deploy/scripts/switch-mode.ps1` instead of
editing the environment variable directly.

## Repository

- `apps/web`: Next.js App Router frontend.
- `apps/api`: Go/Gin API and asynchronous worker.
- `db/migrations`: Goose-compatible PostgreSQL migrations.
- `db/queries`: sqlc query definitions.
- `deploy`: Caddy, Compose, environment examples, and release scripts.

## Checks

```powershell
pnpm install
pnpm --filter web lint
pnpm --filter web build
docker run --rm -e GOPROXY=https://proxy.golang.org,direct `
  -v "${PWD}/apps/api:/src" -w /src golang:1.26.4-alpine `
  sh -c "go vet ./... && go test ./..."
```

## Product modes

Run a preflight before applying a transactional mode conversion:

```powershell
./deploy/scripts/switch-mode.ps1 -Target individual -DryRun -EnvFile .env
./deploy/scripts/switch-mode.ps1 -Target individual -Apply -EnvFile .env
```

The command backs up PostgreSQL, rejects ambiguous ownership or pending
invitations, preserves workspace IDs, updates the database mode marker, and
restarts the application.

## Production notes

- Replace every example secret before deployment.
- Set `APP_URL`, `APP_DOMAIN`, `NEXT_PUBLIC_API_URL`, and `COOKIE_SECURE=true`.
- Configure Resend to deliver invitations and password reset links.
- Keep PostgreSQL, Redis, and MinIO private; expose only Caddy and SSH.

## License

This project is licensed under the [MIT License](LICENSE), permitting personal
and commercial use, modification, and distribution.
