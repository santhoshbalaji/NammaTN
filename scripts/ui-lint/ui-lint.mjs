#!/usr/bin/env node
/**
 * ui-lint — a STRICT gate that keeps feature code on the
 * spartan/ui layer (src/app/ui). See CLAUDE.md "UI widgets".
 *
 * Counts, per feature file under src/app (excluding src/app/ui/** and
 * *.spec.ts; .ts, .html, .css and .scss are all scanned):
 *
 *   raw-button / raw-select / raw-input / raw-textarea / raw-table
 *       a native <button|select|input|textarea|table> tag that carries no
 *       spartan/ui directive attribute (hlm*, brn*, ui* — e.g. hlmBtn,
 *       hlmInput, hlmSelect, hlmTable, hlmToggleGroupItem). `<button hlmBtn>`
 *       is the helm button, not a raw one.
 *   hex           a hex colour literal (#abc, #aabbcc, #aabbccdd) — use tokens.
 *   native-dialog a call to confirm( / alert( / prompt( (incl. window.*) —
 *                 use ConfirmService / ToastService.
 *   inline-style  a static style="…" attribute.
 *
 * STRICT (since design-system step 5, when every count reached 0): any
 * violation in any file fails. There is no baseline file and no way to
 * record exceptions — fix the code (see the hints it prints). `uiBtn` is the
 * initial-bundle button (helm look, no tailwind-merge); it counts as spartan.
 *
 *   npm run ui:lint                 check (CI: the Frontend gate)
 *
 * No dependencies — plain Node.
 */
import { readFileSync, existsSync, readdirSync, statSync } from 'node:fs';
import { join, relative, dirname, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const SRC = join(ROOT, 'src', 'app');
const RETIRED_BASELINE = join(ROOT, 'scripts', 'ui-lint', 'baseline.json');
const EXT = /\.(ts|html|css|scss)$/;

export const RULES = ['raw-button', 'raw-select', 'raw-input', 'raw-textarea', 'raw-table', 'hex', 'native-dialog', 'inline-style'];

/** Files in scope, repo-relative with forward slashes, sorted. */
export function listFiles(dir = SRC) {
  const out = [];
  const walk = (d) => {
    for (const name of readdirSync(d)) {
      const p = join(d, name);
      if (statSync(p).isDirectory()) walk(p);
      else if (EXT.test(name) && !name.endsWith('.spec.ts')) out.push(p);
    }
  };
  walk(dir);
  return out
    .map((p) => relative(ROOT, p).split(sep).join('/'))
    .filter((p) => !p.startsWith('src/app/ui/'))
    .sort();
}

/** Line number (1-based) of an index in a string. */
const lineOf = (text, index) => text.slice(0, index).split('\n').length;

/** End index of a tag that starts at `start` (the '<'), skipping quoted '>'. */
function tagEnd(text, start) {
  let quote = null;
  for (let i = start + 1; i < text.length; i++) {
    const c = text[i];
    if (quote) { if (c === quote) quote = null; continue; }
    if (c === '"' || c === "'") quote = c;
    else if (c === '>') return i;
  }
  return text.length;
}

/** Attribute names in a tag body, e.g. `hlmBtn`, `[disabled]`, `(click)`, `*ngIf`. */
function attrNames(body) {
  const names = [];
  const re = /([\[\(*#@]*[A-Za-z_][\w:.\-\]\)]*)(?:\s*=\s*("[^"]*"|'[^']*'|[^\s>]+))?/g;
  let m;
  while ((m = re.exec(body))) names.push(m[1]);
  return names;
}

const SPARTAN_ATTR = /^[\[\(*]*(hlm|brn|ui)[A-Z]/;
const HEX = /(?<![&\w#])#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{4}|[0-9a-fA-F]{3})(?![0-9a-zA-Z_-])/g;
const NATIVE_DIALOG = /(?<![.\w$])(?:window\.)?(confirm|alert|prompt)\s*\(/g;
const METHOD_DEF = /^\s*(?:(?:public|private|protected|static|async|override)\s+)*(?:confirm|alert|prompt)\s*\([^)]*\)\s*(?::[^{]*)?\{/;
const INLINE_STYLE = /(?<=[\s"'])style\s*=\s*["']/g;

/** Every violation in one file's text: [{ rule, line }]. */
export function scan(text) {
  const hits = [];
  // Raw native widgets.
  const tagRe = /<(button|select|input|textarea|table)(?=[\s>\/])/gi;
  let m;
  while ((m = tagRe.exec(text))) {
    const end = tagEnd(text, m.index);
    const body = text.slice(m.index + m[0].length, end);
    if (!attrNames(body).some((a) => SPARTAN_ATTR.test(a))) {
      hits.push({ rule: `raw-${m[1].toLowerCase()}`, line: lineOf(text, m.index) });
    }
  }
  for (const h of text.matchAll(HEX)) hits.push({ rule: 'hex', line: lineOf(text, h.index) });
  const lines = text.split('\n');
  for (const d of text.matchAll(NATIVE_DIALOG)) {
    const line = lineOf(text, d.index);
    if (METHOD_DEF.test(lines[line - 1])) continue; // a method *named* confirm(), not a call
    hits.push({ rule: 'native-dialog', line });
  }
  for (const s of text.matchAll(INLINE_STYLE)) hits.push({ rule: 'inline-style', line: lineOf(text, s.index) });
  return hits;
}

/** { file: { rule: count } } for files with at least one violation. */
export function countAll(files = listFiles()) {
  const counts = {};
  const where = {};
  for (const f of files) {
    const hits = scan(readFileSync(join(ROOT, f), 'utf8'));
    if (!hits.length) continue;
    counts[f] = {};
    where[f] = {};
    for (const h of hits) {
      counts[f][h.rule] = (counts[f][h.rule] ?? 0) + 1;
      (where[f][h.rule] ??= []).push(h.line);
    }
  }
  return { counts, where };
}

function totals(files) {
  const t = Object.fromEntries(RULES.map((r) => [r, 0]));
  for (const f of Object.values(files)) for (const r of RULES) t[r] += f[r] ?? 0;
  return t;
}

/** Exit code for a set of counts: 0 only when there are none at all. */
export function verdict(counts) {
  return Object.keys(counts).length === 0 ? 0 : 1;
}

function main(argv) {
  if (argv.includes('--update') || argv.includes('--init')) {
    console.error('ui-lint: strict mode — there is no baseline to write. Fix the violations instead.');
    return 1;
  }
  if (existsSync(RETIRED_BASELINE)) {
    console.error('ui-lint: scripts/ui-lint/baseline.json is retired (the gate is strict) — delete it.');
    return 1;
  }
  const { counts, where } = countAll();
  if (verdict(counts) === 0) {
    console.log('ui-lint: ok — 0 violations.');
    return 0;
  }
  const n = Object.values(counts).reduce((a, f) => a + Object.values(f).reduce((x, y) => x + y, 0), 0);
  console.error(`ui-lint: ${n} violation(s) — use the spartan/ui layer instead:\n`);
  for (const f of Object.keys(counts).sort()) {
    for (const rule of RULES) {
      if (!counts[f][rule]) continue;
      console.error(`  ${f}  ${rule}: ${counts[f][rule]}  lines ${where[f][rule].join(', ')}`);
    }
  }
  console.error('\n  raw-* → helm/ui primitives (hlmBtn — or uiBtn in the initial bundle —, hlmInput, hlmSelect,');
  console.error('          hlmTextarea, ui-data-table / ui-editable-table); hex → design tokens;');
  console.error('  native-dialog → ConfirmService / PromptService / ToastService; inline-style → classes.');
  console.error('  See CLAUDE.md "UI widgets" and /design-system.', totals(counts));
  return 1;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  process.exit(main(process.argv.slice(2)));
}
