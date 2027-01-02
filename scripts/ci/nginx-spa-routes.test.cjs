#!/usr/bin/env node
// Guards the nginx "known SPA route" allowlist (map $uri $spa_route in
// nginx/nginx.conf). nginx answers unknown top-level paths with HTTP 404, so a
// new Angular route whose first segment is missing from that map would 404 in
// production. Fails when any route's first path segment isn't in the map.
'use strict';
const fs = require('fs');
const path = require('path');
const assert = require('assert');

const repo = path.resolve(__dirname, '..', '..');
const routes = fs.readFileSync(path.join(repo, 'src/app/app.routes.ts'), 'utf8');
const nginx = fs.readFileSync(path.join(repo, 'nginx/nginx.conf'), 'utf8');

const segments = new Set();
for (const m of routes.matchAll(/path:\s*'([^']*)'/g)) {
  const first = m[1].split('/')[0];
  if (first && first !== '**' && !first.startsWith(':')) segments.add(first);
}
assert.ok(segments.size > 20, `parsed suspiciously few route segments (${segments.size})`);

const mapBlock = nginx.match(/map \$uri \$spa_route \{([\s\S]*?)\n\}/);
assert.ok(mapBlock, 'nginx.conf: map $uri $spa_route block not found');
const alt = mapBlock[1].match(/"~\^\/\(\?:([^)]*)\)\(\?:\/\|\$\)"\s+1;/);
assert.ok(alt, 'nginx.conf: route alternation line not found in $spa_route map');
const allowed = new Set(alt[1].split('|'));

const missing = [...segments].filter((s) => !allowed.has(s)).sort();
assert.deepStrictEqual(missing, [], `add these route segments to $spa_route in nginx/nginx.conf: ${missing.join(', ')}`);
console.log(`nginx-spa-routes: ok (${segments.size} route segments covered)`);

// --- Per-URL <head> via SSI on the client-render shell ----------------------
// `ssi on` must apply ONLY where index.csr.html is served: prerendered pages
// (and everything else) must never pass through SSI.
function locations(conf) {
  const out = [];
  const re = /location\s+([^{]+?)\s*\{/g;
  let m;
  while ((m = re.exec(conf))) {
    let depth = 1;
    let i = re.lastIndex;
    while (depth && i < conf.length) {
      if (conf[i] === '{') depth++;
      else if (conf[i] === '}') depth--;
      i++;
    }
    out.push({ match: m[1].trim(), body: conf.slice(re.lastIndex, i - 1) });
  }
  return out;
}
const confNoComments = nginx.replace(/#[^\n]*/g, '');
const locs = locations(confNoComments);
const ssiLocs = locs.filter((l) => /\bssi\s+on\s*;/.test(l.body)).map((l) => l.match).sort();
assert.deepStrictEqual(ssiLocs, ['= /', '= /index.csr.html', '@spa_not_found', '^~ /embed/'].sort(), `ssi on in unexpected locations: ${ssiLocs}`);
assert.ok(!/^\s*ssi\s+on/m.test(confNoComments.replace(/location[\s\S]*$/, '')), 'ssi must not be enabled at server level');
const seo = locs.find((l) => l.match === '= /__seo/head');
assert.ok(seo, 'nginx.conf: location = /__seo/head missing');
assert.ok(/\binternal\s*;/.test(seo.body), '/__seo/head must be internal');
assert.ok(/proxy_read_timeout\s+\d+(ms|s)\s*;/.test(seo.body), '/__seo/head needs a short proxy_read_timeout');
assert.ok(/proxy_set_header\s+Cookie\s+""/.test(seo.body), '/__seo/head must not forward cookies');
assert.ok(/error_page[^;]*=\s*@seo_empty/.test(seo.body), '/__seo/head errors must map to an empty body');
// The body carries citizen-written text: included, never itself SSI-parsed.
const body = locs.find((l) => l.match === '= /__seo/body');
assert.ok(body, 'nginx.conf: location = /__seo/body missing');
assert.ok(/\binternal\s*;/.test(body.body), '/__seo/body must be internal');
assert.ok(!/\bssi\s+on\b/.test(body.body), '/__seo/body must never enable ssi');
assert.ok(/proxy_pass\s+http:\/\/backend:8080\/seo\/body\s*;/.test(body.body), '/__seo/body must proxy to /seo/body');
assert.ok(/proxy_read_timeout\s+\d+(ms|s)\s*;/.test(body.body), '/__seo/body needs a short proxy_read_timeout');
assert.ok(/proxy_set_header\s+Cookie\s+""/.test(body.body), '/__seo/body must not forward cookies');
assert.ok(/proxy_set_header\s+X-Portal-Host\s+\$is_portal_host/.test(body.body), '/__seo/body must say when the host is a portal');
assert.ok(/error_page[^;]*=\s*@seo_empty/.test(body.body), '/__seo/body errors must map to an empty body');
// The GOTCHA: no `if` + `set` inside `location /` (it swaps in a config without try_files).
const rootLoc = locs.find((l) => l.match === '/');
assert.ok(rootLoc && !/\bset\s+\$/.test(rootLoc.body), 'never `set` inside location /');

// The shell transform: markers added once, defaults kept in the stub, and the
// Dockerfile runs it on the shell only.
const dockerfile = fs.readFileSync(path.join(repo, 'Dockerfile.frontend'), 'utf8');
assert.ok(/ssi-shell\.sh \/usr\/share\/nginx\/html\/index\.csr\.html/.test(dockerfile), 'Dockerfile.frontend must run nginx/ssi-shell.sh on index.csr.html');
const os = require('os');
const { execFileSync } = require('child_process');
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ssi-shell-'));
const shell = path.join(tmp, 'index.csr.html');
fs.copyFileSync(path.join(repo, 'src/index.html'), shell);
execFileSync('sh', [path.join(repo, 'nginx/ssi-shell.sh'), shell], { stdio: 'pipe' });
const out = fs.readFileSync(shell, 'utf8');
assert.strictEqual(out.match(/<title>/g).length, 1, 'one <title> (in the stub)');
assert.ok(!/rel="preload" as="image"/.test(out), 'no picture is preloaded on every page (landing.component.ts does its own)');
assert.strictEqual(out.match(/<meta name="description"/g).length, 1, 'one description (in the stub)');
assert.ok(out.includes('<!--# block name="seo_default" --><title>NammaTN</title><meta name="description"'), 'stub holds the defaults');
assert.ok(out.includes('<!--# include virtual="/__seo/head?$request_uri" stub="seo_default" -->'), 'include added');
assert.ok(out.includes('<html lang="<!--# if expr="$request_uri = /[?&]lang=ta(?![^&])/" -->ta<!--# else -->en<!--# endif -->">'), 'lang switches for ?lang=ta');
assert.ok(
  out.includes('<!--# block name="seo_empty" --><!--# endblock --><app-root><!--# include virtual="/__seo/body?$request_uri" stub="seo_empty" --></app-root>'),
  'body include inside <app-root>, with an empty stub',
);
let rerun = false;
try { execFileSync('sh', [path.join(repo, 'nginx/ssi-shell.sh'), shell], { stdio: 'pipe' }); } catch { rerun = true; }
assert.ok(rerun, 'ssi-shell.sh must refuse an already-processed shell');
fs.rmSync(tmp, { recursive: true, force: true });
const embed = locs.find((l) => l.match === '^~ /embed/');
assert.ok(embed && /try_files\s+\$uri\s+\/index\.csr\.html\s+=404\s*;/.test(embed.body), '/embed/ must serve the shell in-location (an internal redirect drops its framing headers)');
assert.ok(!/security-headers\.inc/.test(embed.body), '/embed/ must not include the frame-denying security headers');
console.log('nginx-ssi-shell: ok (ssi only on the shell; head + body includes and stubs in place)');

// --- No third-party analytics -----------------------------------------------
// The privacy page promises none, so no page may allow Cloudflare's script.
const headers = fs.readFileSync(path.join(repo, 'nginx/security-headers.inc'), 'utf8');
const policies = (nginx + headers).match(/Content-Security-Policy "[^"]*"/g) ?? [];
assert.ok(policies.length >= 2, `expected the page and embed policies, found ${policies.length}`);
for (const p of policies) {
  assert.ok(!p.includes('cloudflareinsights'), 'a Content-Security-Policy allows cloudflareinsights.com');
}
console.log(`nginx-csp: ok (${policies.length} policies, no third-party analytics)`);
