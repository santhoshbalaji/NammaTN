#!/usr/bin/env node
// Regenerate the whole spatially-nested boundary hierarchy from the database:
//   public/geo/tn-state.geojson      1 feature, Tamil Nadu (union of everything)
//   public/geo/tn-districts.geojson  38 districts (union of their taluks)
//   public/geo/tn-divisions.geojson  93 revenue divisions (union of their taluks)
//   public/geo/tn-taluks.geojson     313 sub-districts, the base layer
//
// Every layer is derived from ONE topology-aware pass over the taluk polygons, so
// State ⊇ District ⊇ Division ⊇ Taluk is exact: a parent is precisely the union of
// its children and they share the same edges (no seams, no overhang, no gaps).
//
// WHY THE TALUK LAYER IS THE SINGLE SOURCE OF TRUTH:
// taluks.geom is synced from TNGIS by cmd/synctngis at full resolution, and every
// taluk carries its district_id and revenue_division_id. If each taluk is simplified
// on its own (the old ST_SimplifyPreserveTopology-per-row recipe), a shared border
// simplifies differently on each side and the outlines drift ~150 m apart into white
// seams. mapshaper builds shared topology first, so a shared edge simplifies
// IDENTICALLY on both sides — then dissolving by district / division / (all) yields
// mutually consistent parents.
//
// (Villages are a separate, finer layer synced independently and are nested into
// their taluk by ReconcileJurisdiction in the backend, not here.)
//
// Run after a TNGIS taluk re-sync (from repo root):
//   DATABASE_URL='postgres://user:pass@host:port/db' npm run geo:build
//   npm run geo:min
//
// Requires: psql, and network access for `npx mapshaper`.

import { execFileSync } from 'node:child_process'
import { readFileSync, writeFileSync, mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..')
const DB = process.env.DATABASE_URL
if (!DB) {
  console.error('set DATABASE_URL to the database holding taluks.geom')
  process.exit(1)
}

// Visvalingam simplification retaining 4% of vertices — matches the detail of the
// previous export at a state/district zoom while collapsing the per-feature seams.
// precision 0.0001 deg (~11 m) is what simplify.mjs rounds to anyway.
const SIMPLIFY_PCT = '4%'
const PRECISION = 0.0001

const OUT = {
  state: join(ROOT, 'public/geo/tn-state.geojson'),
  districts: join(ROOT, 'public/geo/tn-districts.geojson'),
  divisions: join(ROOT, 'public/geo/tn-divisions.geojson'),
  taluks: join(ROOT, 'public/geo/tn-taluks.geojson'),
}
const CRS = { type: 'name', properties: { name: 'urn:ogc:def:crs:OGC::CRS84' } }

const tmp = mkdtempSync(join(tmpdir(), 'tn-geo-'))
const fullresPath = join(tmp, 'taluks-fullres.geojson')     // straight from the DB
const simplifiedPath = join(tmp, 'taluks-simplified.geojson') // mapshaper output
const dissolveSrcPath = join(tmp, 'dissolve-src.geojson')     // simplified + null-restored
const distTmp = join(tmp, 'districts.geojson')
const divTmp = join(tmp, 'divisions.geojson')
const stateTmp = join(tmp, 'state.geojson')

const mapshaper = (args) =>
  execFileSync('npx', ['--yes', 'mapshaper', ...args], { stdio: ['ignore', 'inherit', 'inherit'] })
const load = (p) => JSON.parse(readFileSync(p, 'utf8'))

// 1. Full-resolution export. Each taluk carries its district AND revenue division so
//    the dissolves below have keys to group on. jsonb doesn't preserve key order;
//    properties are re-emitted in the committed order in JS. ORDER BY t.lgd_code
//    keeps re-exports stable.
const SQL = `SELECT jsonb_build_object(
  'type','FeatureCollection',
  'features', jsonb_agg(jsonb_build_object(
    'type','Feature',
    'geometry', ST_AsGeoJSON(t.geom)::jsonb,
    'properties', jsonb_build_object(
      'taluk',t.name,'district',d.name,'taluk_lgd',t.lgd_code,'district_lgd',d.lgd_code,
      'division',rd.name,'division_id',t.revenue_division_id)
  ) ORDER BY t.lgd_code)
)::text
FROM taluks t
JOIN districts d ON d.id = t.district_id
LEFT JOIN revenue_divisions rd ON rd.id = t.revenue_division_id
WHERE t.geom IS NOT NULL;`

console.log('1/6  exporting full-resolution taluks (with district + division) from the database…')
const raw = execFileSync('psql', [DB, '-tAc', SQL], { maxBuffer: 512 * 1024 * 1024 }).toString()
const fullres = JSON.parse(raw)
if (!fullres.features || fullres.features.length < 300) {
  console.error(`refusing to write: only ${fullres.features?.length ?? 0} taluks have geometry — re-run the TNGIS taluk sync first`)
  process.exit(1)
}
writeFileSync(fullresPath, JSON.stringify(fullres))

// 2. Topology-aware simplify (shared edges simplify identically → no seams).
console.log(`2/6  simplifying (topology-aware, ${SIMPLIFY_PCT}) with mapshaper…`)
mapshaper([fullresPath, '-simplify', SIMPLIFY_PCT, 'keep-shapes', '-o', `precision=${PRECISION}`, simplifiedPath])

// 3. Dissolve source = simplified geometry, restoring any taluk mapshaper nulled
//    (degenerate ~0-area source rows, e.g. Alangudi) from the full-res export, so
//    every taluk_lgd survives and all four layers dissolve from one consistent set.
const simpByLgd = new Map(load(simplifiedPath).features.map((f) => [f.properties.taluk_lgd, f.geometry]))
let restored = 0
const srcFeatures = fullres.features.map((f) => {
  const p = f.properties
  let geometry = simpByLgd.get(p.taluk_lgd)
  if (!geometry) { geometry = f.geometry; restored++ }
  return { type: 'Feature', geometry, properties: { ...p } }
})
writeFileSync(dissolveSrcPath, JSON.stringify({ type: 'FeatureCollection', features: srcFeatures }))

// 4. Dissolve into the three parent layers (all from the one source).
console.log('3/6  dissolving → districts, divisions, state…')
mapshaper([dissolveSrcPath, '-dissolve', 'district_lgd', 'copy-fields=district', '-rename-fields', 'lgd_code=district_lgd', '-o', distTmp])
mapshaper([dissolveSrcPath, '-dissolve', 'division_id', 'copy-fields=division,district,district_lgd', '-o', divTmp])
mapshaper([dissolveSrcPath, '-each', 'tn=1', '-dissolve', 'tn', '-o', stateTmp]) // constant key → one feature

// 5. Assemble + normalize each layer to a stable schema/order, then write.
console.log('4/6  assembling normalized layers…')

// taluks: base layer, committed 4-key schema (drop the dissolve-only division fields).
const talukFeatures = srcFeatures.map((f) => ({
  type: 'Feature',
  geometry: f.geometry,
  properties: {
    taluk: f.properties.taluk, district: f.properties.district,
    taluk_lgd: f.properties.taluk_lgd, district_lgd: f.properties.district_lgd,
  },
})) // already ordered by taluk_lgd
writeFileSync(OUT.taluks, JSON.stringify({ type: 'FeatureCollection', features: talukFeatures }))

// districts: sorted by lgd_code.
const districtFeatures = load(distTmp).features
  .map((f) => ({ type: 'Feature', properties: { lgd_code: f.properties.lgd_code, district: f.properties.district }, geometry: f.geometry }))
  .sort((a, b) => a.properties.lgd_code - b.properties.lgd_code)
writeFileSync(OUT.districts, JSON.stringify({ type: 'FeatureCollection', name: 'tn-districts', crs: CRS, features: districtFeatures }))

// divisions: sorted by (district_lgd, division). division_id keys it to the API's
// revenue_division_id; district_lgd + division are the stable human match.
const divisionFeatures = load(divTmp).features
  .map((f) => ({
    type: 'Feature',
    properties: {
      division_id: f.properties.division_id, division: f.properties.division,
      district: f.properties.district, district_lgd: f.properties.district_lgd,
    },
    geometry: f.geometry,
  }))
  .sort((a, b) => a.properties.district_lgd - b.properties.district_lgd || String(a.properties.division).localeCompare(String(b.properties.division)))
writeFileSync(OUT.divisions, JSON.stringify({ type: 'FeatureCollection', name: 'tn-divisions', crs: CRS, features: divisionFeatures }))

// state: single Tamil Nadu feature.
const stateGeom = load(stateTmp).features[0].geometry
writeFileSync(OUT.state, JSON.stringify({
  type: 'FeatureCollection', name: 'tn-state', crs: CRS,
  features: [{ type: 'Feature', properties: { name: 'Tamil Nadu', state_lgd: 33 }, geometry: stateGeom }],
}))

console.log(`5/6  wrote  1 state · ${districtFeatures.length} districts · ${divisionFeatures.length} divisions · ${talukFeatures.length} taluks (${restored} degenerate restored)`)
console.log('6/6  now round coordinates + satisfy the drift gate:  npm run geo:min')
