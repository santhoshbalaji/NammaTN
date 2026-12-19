#!/usr/bin/env bash
#
# Tamil Nadu Arasu — one-command local launcher.
# Starts: PostgreSQL + Go API (Docker), seeds data on first run, then the Angular dev server.
#
# Usage:
#   ./run.sh            # start everything
#   ./run.sh --reseed   # force re-seed jurisdiction data
#
set -euo pipefail
cd "$(dirname "$0")"

echo "==> Tamil Nadu Arasu launcher"

# 1. Prerequisites
command -v docker >/dev/null    || { echo "ERROR: Docker is required. Install Docker Desktop and retry."; exit 1; }
command -v node >/dev/null      || { echo "ERROR: Node.js 20+ is required."; exit 1; }
docker info >/dev/null 2>&1      || { echo "ERROR: Docker is installed but not running. Start Docker Desktop and retry."; exit 1; }

# 2. Environment file
if [ ! -f .env ]; then
  echo "==> Creating .env from .env.example"
  cp .env.example .env
fi

# 3. Database + backend API
echo "==> Starting PostgreSQL + Go API (docker compose up --build)"
docker compose up -d --build

# 4. Wait for the API to be ready
echo "==> Waiting for backend on http://localhost:8080 ..."
for i in $(seq 1 60); do
  if curl -sf http://localhost:8080/readyz >/dev/null 2>&1; then echo "    backend ready."; break; fi
  sleep 2
  [ "$i" = "60" ] && echo "    (still waiting — check 'docker compose logs backend')"
done

# 5. Seed jurisdiction data (first run, or when --reseed is passed)
if [ "${1:-}" = "--reseed" ]; then
  echo "==> Re-seeding jurisdiction data (FORCE_SEED=true)"
  FORCE_SEED=true docker compose --profile seed run --rm seed
else
  echo "==> Seeding jurisdiction data (skips if already seeded)"
  docker compose --profile seed run --rm seed || echo "    (seed step skipped/failed — run './run.sh --reseed' if data is missing)"
fi

# 6. Frontend
echo "==> Installing frontend dependencies (if needed)"
[ -d node_modules ] || npm install

echo "==> Starting Angular dev server on http://localhost:4200"
echo "    Default admin login:  admin@example.com / admin123"
echo "    Press Ctrl+C to stop the frontend. Run 'docker compose down' to stop the API + DB."
npm start
