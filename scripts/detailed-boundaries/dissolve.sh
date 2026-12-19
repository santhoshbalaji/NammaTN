#!/bin/bash
# Load the TNGIS TSVs (from pull_tngis.py), dissolve every assembly constituency, and
# export backend/internal/store/detailed_boundaries_snapshot.json.
#
# Each seat's geom_detailed = a ward union (ULB wards + corporation wards) where it
# covers the coarse outline well (>=2 wards, area ratio 0.85-1.30, finest for cities),
# else a revenue-village union (>=3 villages, ratio 0.80-1.35, finest for rural), else
# it stays on the coarse geom. The export is area-scaled ST_SimplifyPreserveTopology so
# small urban seats stay crisp while huge rural unions are trimmed (~3 MB total).
#
# Needs a Postgres/PostGIS with the assembly_constituencies + corporation_wards data
# (the local dev DB). Set PGURL or the DB_* vars below. Requires the pulled TSVs at
# /tmp/tngis/{villages,ulbwards}.tsv readable by the DB server (copied in below).
set -euo pipefail
DB_CONTAINER="${DB_CONTAINER:-nammatn-portal-db}"
DB_USER="${DB_USER:-app}"
DB_NAME="${DB_NAME:-app}"
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
SNAP="$REPO/backend/internal/store/detailed_boundaries_snapshot.json"
PSQL() { docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" "$@"; }

# strip stray CRs, then load into the container for server-side COPY
tr -d '\r' < /tmp/tngis/villages.tsv > /tmp/tngis/villages.clean && mv /tmp/tngis/villages.clean /tmp/tngis/villages.tsv
tr -d '\r' < /tmp/tngis/ulbwards.tsv > /tmp/tngis/ulbwards.clean && mv /tmp/tngis/ulbwards.clean /tmp/tngis/ulbwards.tsv
docker cp /tmp/tngis/villages.tsv "$DB_CONTAINER:/tmp/villages.tsv"
docker cp /tmp/tngis/ulbwards.tsv "$DB_CONTAINER:/tmp/ulbwards.tsv"

echo "== load villages + ULB wards =="
PSQL -c "
  DROP TABLE IF EXISTS stg_villages; CREATE TABLE stg_villages(name text,district text,geojson text);
  COPY stg_villages FROM '/tmp/villages.tsv' WITH (FORMAT text, DELIMITER E'\t');
  DROP TABLE IF EXISTS tngis_villages;
  CREATE TABLE tngis_villages AS SELECT ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON(geojson),4326)) geom FROM stg_villages WHERE geojson<>'';
  CREATE INDEX ON tngis_villages USING GIST(geom);
  DROP TABLE IF EXISTS stg_ulbwards; CREATE TABLE stg_ulbwards(ulbname text,ward text,geojson text);
  COPY stg_ulbwards FROM '/tmp/ulbwards.tsv' WITH (FORMAT text, DELIMITER E'\t');
  DROP TABLE IF EXISTS tngis_ulbwards;
  CREATE TABLE tngis_ulbwards AS SELECT ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON(geojson),4326)) geom FROM stg_ulbwards WHERE geojson<>'';
  CREATE INDEX ON tngis_ulbwards USING GIST(geom);
  DROP TABLE IF EXISTS ac_valid;
  CREATE TABLE ac_valid AS SELECT id, ST_MakeValid(geom) geom, ST_Area(ST_MakeValid(geom)) area FROM assembly_constituencies WHERE geom IS NOT NULL;
  CREATE INDEX ON ac_valid USING GIST(geom);"

echo "== dissolve (ward union, then village union) =="
PSQL -c "SET statement_timeout='900s';
  DROP TABLE IF EXISTS ac_ward_dissolve; CREATE TABLE ac_ward_dissolve AS
  WITH w AS (SELECT row_number() OVER () wid, ST_MakeValid(geom) geom FROM (
      SELECT geom FROM tngis_ulbwards UNION ALL SELECT geom FROM corporation_wards WHERE geom IS NOT NULL) a),
  best AS (SELECT DISTINCT ON (w.wid) w.wid, ac.id ac_id, w.geom FROM w JOIN ac_valid ac ON ST_Intersects(w.geom,ac.geom)
           ORDER BY w.wid, ST_Area(ST_Intersection(w.geom,ac.geom)) DESC),
  uni AS (SELECT ac_id, count(*) wards, ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Union(geom)),3)) g FROM best GROUP BY ac_id)
  SELECT uni.ac_id, uni.wards, uni.g, ST_Area(uni.g)/NULLIF(ac.area,0) ratio FROM uni JOIN ac_valid ac ON ac.id=uni.ac_id;

  DROP TABLE IF EXISTS ac_vill_dissolve; CREATE TABLE ac_vill_dissolve AS
  WITH v AS (SELECT row_number() OVER () vid, geom FROM tngis_villages),
  best AS (SELECT DISTINCT ON (v.vid) v.vid, ac.id ac_id, v.geom FROM v JOIN ac_valid ac ON ST_Intersects(v.geom,ac.geom)
           ORDER BY v.vid, ST_Area(ST_Intersection(v.geom,ac.geom)) DESC),
  uni AS (SELECT ac_id, count(*) villages, ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Union(geom)),3)) g FROM best GROUP BY ac_id)
  SELECT uni.ac_id, uni.villages, uni.g, ST_Area(uni.g)/NULLIF(ac.area,0) ratio FROM uni JOIN ac_valid ac ON ac.id=uni.ac_id;

  UPDATE assembly_constituencies ac SET geom_detailed = COALESCE(
      (SELECT g FROM ac_ward_dissolve d WHERE d.ac_id=ac.id AND d.wards>=2 AND d.ratio BETWEEN 0.85 AND 1.30),
      (SELECT g FROM ac_vill_dissolve d WHERE d.ac_id=ac.id AND d.villages>=3 AND d.ratio BETWEEN 0.80 AND 1.35)),
    updated_at=now();
  SELECT 'geom_detailed on '||count(*) FILTER (WHERE geom_detailed IS NOT NULL)||' / '||count(*)||' seats' FROM assembly_constituencies;"

echo "== fill any still-coarse seat: union every ward+village majority-inside it =="
PSQL -c "SET statement_timeout='600s';
  WITH units AS (SELECT geom FROM tngis_ulbwards UNION ALL SELECT geom FROM corporation_wards WHERE geom IS NOT NULL UNION ALL SELECT geom FROM tngis_villages)
  UPDATE assembly_constituencies ac SET geom_detailed = (
      SELECT ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Union(ST_MakeValid(u.geom))),3))
      FROM units u, ac_valid av WHERE av.id=ac.id AND ST_Intersects(u.geom,av.geom)
        AND ST_Area(ST_Intersection(ST_MakeValid(u.geom),av.geom))/NULLIF(ST_Area(ST_MakeValid(u.geom)),0) > 0.5
    ), updated_at=now()
  WHERE ac.geom_detailed IS NULL AND ac.geom IS NOT NULL;
  SELECT 'geom_detailed now on '||count(*) FILTER (WHERE geom_detailed IS NOT NULL)||' / '||count(*)||' seats' FROM assembly_constituencies;"

echo "== export area-scaled-simplified snapshot -> $SNAP =="
PSQL -tAc "
  WITH s AS (SELECT ac_number,name,
    ST_SimplifyPreserveTopology(geom_detailed, LEAST(0.00035, GREATEST(0.00002, 0.0007*sqrt(ST_Area(geom_detailed))))) g
    FROM assembly_constituencies WHERE geom_detailed IS NOT NULL)
  SELECT json_agg(json_build_object('acNumber',ac_number,'name',name,'geometry',ST_AsGeoJSON(g,6)::json) ORDER BY ac_number)::text FROM s;" > "$SNAP"
echo "wrote $(wc -c < "$SNAP") bytes"
