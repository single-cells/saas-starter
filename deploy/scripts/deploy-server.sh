#!/bin/sh
set -eu

ENVIRONMENT="$1"
VERSION="$2"
ARTIFACT="$3"
ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)"
cd "$ROOT"

sha256sum -c "releases/$ARTIFACT.sha256"
docker load -i "releases/$ARTIFACT"

export API_IMAGE="saas-api:$VERSION"
export WORKER_IMAGE="saas-worker:$VERSION"
export WEB_IMAGE="saas-web:$VERSION"

ENV_FILE="deploy/env/$ENVIRONMENT.env"
mkdir -p backups
docker compose --env-file "$ENV_FILE" exec -T postgres \
  pg_dump -U "$(grep '^POSTGRES_USER=' "$ENV_FILE" | cut -d= -f2-)" \
  -d "$(grep '^POSTGRES_DB=' "$ENV_FILE" | cut -d= -f2-)" \
  --clean --if-exists > "backups/pre-deploy-$VERSION.sql"

docker compose --env-file "$ENV_FILE" -f compose.yaml -f deploy/compose/compose.server.yaml \
  up -d --no-build api worker web

attempt=0
until docker compose --env-file "$ENV_FILE" exec -T api wget -qO- http://localhost:8080/health/ready; do
  attempt=$((attempt + 1))
  [ "$attempt" -ge 12 ] && { echo "deployment health check failed"; exit 1; }
  sleep 5
done

echo "deployment $VERSION completed"

