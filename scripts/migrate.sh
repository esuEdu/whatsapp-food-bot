#!/usr/bin/env bash
# Apply the SQL migrations in migrations/ to the target database, in order.
#
# Intended for the initial Neon setup. The files are plain CREATE statements
# and are NOT idempotent, so run this once against a fresh database.
#
# Usage:
#   DATABASE_URL="postgres://...neon.tech/neondb?sslmode=require" ./scripts/migrate.sh
# or, from the repo root with a populated .env:
#   ./scripts/migrate.sh
#
# Requires the psql client. If you don't have it locally, run it in a container:
#   docker run --rm -e DATABASE_URL -v "$PWD/migrations:/m" postgres:16-alpine \
#     sh -c 'for f in $(ls /m/*.sql | sort); do echo ">> $f"; psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$f"; done'
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"

if [[ -z "${DATABASE_URL:-}" && -f "$ROOT/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$ROOT/.env"
  set +a
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "error: DATABASE_URL is not set (export it or add it to .env)" >&2
  exit 1
fi

if ! command -v psql >/dev/null 2>&1; then
  echo "error: psql not found. See the container fallback in this script's header." >&2
  exit 1
fi

shopt -s nullglob
migrations=("$ROOT"/migrations/*.sql)
if [[ ${#migrations[@]} -eq 0 ]]; then
  echo "error: no migration files found in $ROOT/migrations" >&2
  exit 1
fi

IFS=$'\n' migrations=($(sort <<<"${migrations[*]}")); unset IFS

for f in "${migrations[@]}"; do
  echo ">> applying $(basename "$f")"
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$f"
done

echo "migrations applied successfully"
