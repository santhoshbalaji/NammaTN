#!/usr/bin/env bash
# Export FULL-RESOLUTION taluk polygons from taluks.geom in the database.
#
# This is step 1 of the boundary build and is normally driven by
# scripts/geo/build-boundaries.mjs (`npm run geo:build`) — you rarely run it
# directly. It intentionally does NOT simplify: simplification is done
# topology-aware in mapshaper so borders shared by two taluks simplify
# identically and don't drift apart into white seams. (The previous recipe
# simplified per-feature here with ST_SimplifyPreserveTopology, which caused
# exactly those seams.)
#
# WHY THE DATABASE: taluks.geom is synced from TNGIS (generic_viewer:taluk_boundary,
# 313 sub-districts) by cmd/synctngis, and the district each taluk belongs to comes
# from our own taluks.district_id — so both the geometry and the district grouping
# are current. The map keys taluk clickability on taluk_lgd, so every taluk's
# lgd_code must appear in the output. Run after any taluk boundary re-sync.
#
#   # 1. make sure the DB has current taluk geometry + LGD codes:
#   #    DATABASE_URL=... go run ./cmd/synctngis     (from backend/)
#   # 2. build both boundary layers (calls this script, then simplify + dissolve):
#   DATABASE_URL='postgres://user:pass@host:port/db' npm run geo:build
#   npm run geo:min
#
# Standalone (writes full-resolution GeoJSON to $1, default a temp file):
#   DATABASE_URL='postgres://…' scripts/geo/export-taluks-from-db.sh /tmp/taluks.geojson
#
# Requires psql.
set -euo pipefail

: "${DATABASE_URL:?set DATABASE_URL to the database holding taluks.geom}"
OUT="${1:-$(mktemp)}"

read -r -d '' SQL <<'EOSQL' || true
-- ORDER BY inside the aggregate: without it Postgres emits features in whatever
-- order the scan produced, so re-exporting an unchanged database churns the file
-- for no reason. jsonb doesn't preserve key order — the downstream build re-emits
-- properties in the committed order.
SELECT jsonb_build_object(
  'type', 'FeatureCollection',
  'features', jsonb_agg(jsonb_build_object(
    'type', 'Feature',
    'geometry', ST_AsGeoJSON(t.geom)::jsonb,
    'properties', jsonb_build_object(
      'taluk', t.name,
      'district', d.name,
      'taluk_lgd', t.lgd_code,
      'district_lgd', d.lgd_code)
  ) ORDER BY t.lgd_code)
)::text
FROM taluks t
JOIN districts d ON d.id = t.district_id
WHERE t.geom IS NOT NULL;
EOSQL

tmp="$(mktemp)"
psql "$DATABASE_URL" -tAc "$SQL" > "$tmp"

n=$(python3 -c "import json; print(len(json.load(open('$tmp'))['features']))")
if [ "$n" -lt 300 ]; then
  echo "refusing to write: only $n taluks have geometry — re-run the TNGIS taluk sync first" >&2
  rm -f "$tmp"; exit 1
fi
mv "$tmp" "$OUT"
echo "wrote $n full-resolution taluks to $OUT"
