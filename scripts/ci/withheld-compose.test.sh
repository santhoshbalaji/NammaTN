#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/../.."
export APP_ENV=development
export WITHHELD_PHONE_KEY=withheld-compose-test-value

config=$(CARTO_BASEMAP_API_KEY=fixture CF_TUNNEL_TOKEN=fixture \
  MINIO_ROOT_USER=fixture MINIO_ROOT_PASSWORD=fixture \
  MINIO_CORS_ORIGIN=https://app.example.test \
  STORAGE_EXTERNAL_ENDPOINT=https://media.example.test \
  STORAGE_PUBLIC_BASE=https://media.example.test/uploads \
  docker compose --env-file /dev/null -f docker-compose.yml -f docker-compose.prod.yml \
    config --format json)

python3 -c '
import json
import os
import sys

environment = json.load(sys.stdin)["services"]["backend"]["environment"]
if environment.get("APP_ENV") != "production":
    sys.exit("Production Compose backend must set APP_ENV=production")
if environment.get("WITHHELD_PHONE_KEY") != os.environ["WITHHELD_PHONE_KEY"]:
    sys.exit("Production Compose backend must pass through WITHHELD_PHONE_KEY")
' <<< "$config"
