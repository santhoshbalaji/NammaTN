#!/usr/bin/env node
// Shrinks the TN boundary GeoJSON by rounding coordinate precision. At a
// state-wide zoom the district/taluk outlines never need sub-~11 m precision, so
// trimming the 6–15 decimal places the source carries cuts the payload (and the
// first-map transfer) substantially with no visible change. Idempotent.
//
//   node scripts/geo/simplify.mjs            # rewrite the files in place
//   node scripts/geo/simplify.mjs --check    # CI: fail if a file isn't reduced

import { readFileSync, writeFileSync, statSync } from 'node:fs'
import { resolve, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..', '..')
const DECIMALS = 4
const FILES = [
  'public/geo/tn-state.geojson',
  'public/geo/tn-districts.geojson',
  'public/geo/tn-divisions.geojson',
  'public/geo/tn-taluks.geojson',
]
const check = process.argv.includes('--check')

const round = (n) => Math.round(n * 1e4) / 1e4

// Recursively round every [lng,lat] pair in a coordinates tree.
function roundCoords(c) {
  if (typeof c[0] === 'number') {
    for (let i = 0; i < c.length; i++) c[i] = round(c[i])
    return c
  }
  for (const sub of c) roundCoords(sub)
  return c
}

let failed = false
for (const rel of FILES) {
  const abs = resolve(ROOT, rel)
  const before = statSync(abs).size
  const gj = JSON.parse(readFileSync(abs, 'utf8'))
  for (const f of gj.features ?? []) {
    if (f.geometry?.coordinates) roundCoords(f.geometry.coordinates)
  }
  // Serialize compactly (no pretty-print) — these are data assets, not edited by hand.
  const out = JSON.stringify(gj)
  const after = Buffer.byteLength(out)
  if (check) {
    const current = readFileSync(abs, 'utf8')
    if (current !== out) {
      console.error(`DRIFT: ${rel} is not minimized — run \`node scripts/geo/simplify.mjs\``)
      failed = true
    }
    continue
  }
  writeFileSync(abs, out)
  const pct = (((before - after) / before) * 100).toFixed(1)
  console.log(`${rel}: ${(before / 1024).toFixed(0)} KB → ${(after / 1024).toFixed(0)} KB (-${pct}%)`)
}
if (failed) process.exit(1)
