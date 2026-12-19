#!/bin/bash
# Load the TNGIS ward TSVs (from pull_tngis.py), merge the two ward layers, and
# export backend/internal/store/ward_boundaries_snapshot.json — the offline ward
# registry the backend boot-imports into local_bodies (the prod VPS is firewalled
# from the TNGIS GeoServer, so it can't fetch these live).
#
# Sources, merged per urban local body (ULB):
#   - generic_viewer:urban_local_bodies — authoritative (LGD codes, zones): all 25
#     corporations ward-by-ward + ~49 more ULBs with wards, plus one OUTLINE
#     polygon for each remaining town.
#   - Pm_Gati_Sakthi:ulb_ward_boundaries — fills per-ward detail for ~20 ULBs the
#     first layer only carries as outlines (Karur, Sivakasi, Namakkal …). Each PGS
#     ward is assigned to the ULB it overlaps most (the layer has no district
#     column and its names are unreliable — "Palani ", "KRISHNAGIRI").
#
# The export carries every ULB outline (642 towns — used for local-body routing
# containment statewide) and every merged ward polygon, simplified + 5-decimal
# coordinates to bound the embed size.
#
# Needs the local dev Postgres/PostGIS (any DB with PostGIS works — only scratch
# ws_* tables are touched). Honours DB_CONTAINER / DB_USER / DB_NAME.
set -euo pipefail
DB_CONTAINER="${DB_CONTAINER:-nammatn-portal-db}"
DB_USER="${DB_USER:-app}"
DB_NAME="${DB_NAME:-app}"
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
SNAP="$REPO/backend/internal/store/ward_boundaries_snapshot.json"
PSQL() { docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" "$@"; }

tr -d '\r' < /tmp/tngis/ulb_full.tsv  > /tmp/tngis/ulb_full.clean  && mv /tmp/tngis/ulb_full.clean  /tmp/tngis/ulb_full.tsv
tr -d '\r' < /tmp/tngis/pgs_wards.tsv > /tmp/tngis/pgs_wards.clean && mv /tmp/tngis/pgs_wards.clean /tmp/tngis/pgs_wards.tsv
docker cp /tmp/tngis/ulb_full.tsv  "$DB_CONTAINER:/tmp/ulb_full.tsv"
docker cp /tmp/tngis/pgs_wards.tsv "$DB_CONTAINER:/tmp/pgs_wards.tsv"

echo "== load the two ward layers =="
PSQL -c "
  DROP TABLE IF EXISTS ws_stg_uw; CREATE TABLE ws_stg_uw(dname text,dcode text,ulb text,ulb_lgd text,ulb_type text,ward text,ward_lgd text,zone_no text,zone_name text,geojson text);
  COPY ws_stg_uw FROM '/tmp/ulb_full.tsv' WITH (FORMAT text, DELIMITER E'\t');
  DROP TABLE IF EXISTS ws_stg_pgs; CREATE TABLE ws_stg_pgs(ulbname text,zone text,ward text,wardcode text,geojson text);
  COPY ws_stg_pgs FROM '/tmp/pgs_wards.tsv' WITH (FORMAT text, DELIMITER E'\t');"

echo "== normalise + spatialise =="
PSQL -c "SET statement_timeout='600s';
  DROP TABLE IF EXISTS ws_uw; CREATE TABLE ws_uw AS
  SELECT row_number() OVER () rid,
         trim(dname) dname,
         NULLIF(regexp_replace(dcode,'\D','','g'),'')::int dcode,
         trim(ulb) ulb,
         COALESCE(NULLIF(regexp_replace(ulb_lgd,'\D','','g'),''),'0')::bigint ulb_lgd,
         trim(ulb_type) ulb_type,
         ltrim(trim(ward),'0') ward,                -- '024' -> '24'; outlines ('','000') -> ''
         trim(ward_lgd) ward_lgd,
         CASE WHEN trim(zone_no) <> ''
              THEN COALESCE(NULLIF(trim(zone_name),''), 'Zone '||trim(zone_no))
              ELSE '' END zone_label,
         ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON(geojson),4326))),3)) geom
  FROM ws_stg_uw WHERE geojson <> '';
  CREATE INDEX ON ws_uw USING GIST(geom);

  DROP TABLE IF EXISTS ws_pgs; CREATE TABLE ws_pgs AS
  SELECT row_number() OVER () rid,
         trim(ulbname) ulbname,
         ltrim(trim(ward),'0') ward,
         trim(wardcode) wardcode,
         CASE WHEN trim(zone) NOT IN ('','0') THEN 'Zone '||trim(zone) ELSE '' END zone_label,
         ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON(geojson),4326))),3)) geom
  FROM ws_stg_pgs WHERE geojson <> '' AND ltrim(trim(ward),'0') <> '';
  CREATE INDEX ON ws_pgs USING GIST(geom);"

echo "== ULB registry: outline + per-ward coverage flag =="
PSQL -c "SET statement_timeout='600s';
  DROP TABLE IF EXISTS ws_agg; CREATE TABLE ws_agg AS
  SELECT COALESCE(NULLIF(ulb_lgd,0)::text, lower(ulb)||'|'||COALESCE(dcode::text,'')) ukey,
         max(ulb) name, max(ulb_type) utype, max(dname) dname, max(dcode) dcode,
         max(ulb_lgd) lgd,
         count(*) n,
         count(*) FILTER (WHERE ward <> '') nw,
         ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Buffer(ST_Union(geom),0)),3)) outline
  FROM ws_uw
  GROUP BY 1;
  CREATE INDEX ON ws_agg USING GIST(outline);
  SELECT count(*)||' ULBs, '||count(*) FILTER (WHERE n>1 AND nw >= n-1)||' per-ward covered' FROM ws_agg;"

echo "== assign PGS wards to their ULB by max overlap; keep only outline-only ULBs =="
PSQL -c "SET statement_timeout='600s';
  DROP TABLE IF EXISTS ws_pgs_assign; CREATE TABLE ws_pgs_assign AS
  SELECT DISTINCT ON (p.rid) p.rid, p.ward, p.wardcode, p.zone_label, p.geom, a.ukey
  FROM ws_pgs p JOIN ws_agg a ON ST_Intersects(p.geom, a.outline)
  ORDER BY p.rid, ST_Area(ST_Intersection(p.geom, a.outline)) DESC;
  SELECT count(*)||' PGS wards assigned, '||
         count(*) FILTER (WHERE ukey IN (SELECT ukey FROM ws_agg WHERE NOT (n>1 AND nw >= n-1)))||' fill outline-only ULBs'
  FROM ws_pgs_assign;"

echo "== merged ward set =="
PSQL -c "SET statement_timeout='600s';
  DROP TABLE IF EXISTS ws_wards; CREATE TABLE ws_wards AS
  -- authoritative per-ward ULBs from urban_local_bodies
  SELECT a.ukey, w.ward, w.ward_lgd, w.zone_label, w.geom
  FROM ws_uw w
  JOIN ws_agg a ON a.ukey = COALESCE(NULLIF(w.ulb_lgd,0)::text, lower(w.ulb)||'|'||COALESCE(w.dcode::text,''))
  WHERE a.n > 1 AND a.nw >= a.n-1 AND w.ward <> ''
  UNION ALL
  -- PGS filler for ULBs the first layer only outlines
  SELECT p.ukey, p.ward, p.wardcode, p.zone_label, p.geom
  FROM ws_pgs_assign p
  WHERE p.ukey IN (SELECT ukey FROM ws_agg WHERE NOT (n>1 AND nw >= n-1));
  -- one row per (ulb, ward no)
  DELETE FROM ws_wards a USING ws_wards b
  WHERE a.ctid < b.ctid AND a.ukey = b.ukey AND a.ward = b.ward;
  SELECT count(*)||' merged wards across '||count(DISTINCT ukey)||' ULBs' FROM ws_wards;"

echo "== export snapshot -> $SNAP =="
PSQL -tAc "
  SELECT json_build_object(
    'ulbs', (SELECT json_agg(json_build_object(
                'key', ukey, 'name', name, 'lgd', lgd, 'type', utype,
                'district', dname, 'districtLgd', dcode,
                'geometry', ST_AsGeoJSON(ST_SimplifyPreserveTopology(outline,0.00015),5)::json)
              ORDER BY name) FROM ws_agg),
    'wards', (SELECT json_agg(json_build_object(
                'ulbKey', ukey, 'ward', ward, 'wardLgd', ward_lgd, 'zone', zone_label,
                'geometry', ST_AsGeoJSON(ST_SimplifyPreserveTopology(geom,0.00008),5)::json)
              ORDER BY ukey, ward) FROM ws_wards)
  )::text;" > "$SNAP"
echo "wrote $(wc -c < "$SNAP") bytes"
