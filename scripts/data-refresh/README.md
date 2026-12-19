# Reviewed reference refresh

The 13 October 2026 refresh is embedded in the server and applied to existing or
new databases after the normal schemas/seeds. It is not a network fetch at startup.
`reference_data_refreshes` records a version and source-response hashes in the
same transaction as the changes. A failed import rolls back; a restart preserves
later edits. The separately versioned cabinet seed also preserves later edits.

`prepare_snapshot.py CACHE` parses the reviewed official HTML/JSON/PDF responses.
`prepare_spatial_snapshot.py CACHE` normalizes complete TNGIS WFS responses and
writes a deterministic compressed snapshot. Run both from the repository root.
Their fixed dates, expected counts, property mappings and exceptions belong to
this reviewed release; a future refresh requires a new review and version.

Cache names used by the reference parser: `mlas.raw`, `eci-35.raw`, `eci-101.raw`,
`secretaries.raw`, `collectors.raw`, `theni.raw`, `heads.raw`, `ministers.raw`,
`police.raw`, `police-org-<orgId>.raw` and each delivery PDF basename with `.raw`.
The spatial parser uses `gis-police_stations.raw`, `gis-tn_substation.raw`,
`gis-reservoir.raw`, `gis-highways_division_gis.raw`, `gis-health.raw`, and
`health-full.jsonl` (one retrieval receipt containing the health request URL).
Exact requests and SHA-256 hashes are in the snapshots and public coverage report.
Cabinet entries are reviewed separately in `backend/internal/deptdata/ministers.go`;
the reference parser records their official source receipt, not a generated roster.
Raw caches are not committed. Retrieve government data with normal TLS validation;
failed or incomplete responses must not replace the working snapshot.

Before making a new version, resolve changed/unknown department names, inspect
competing sources, verify elected winners separately from candidates, distinguish
event dates from release dates, and visually inspect referenced PDFs. Do not update
the July IAS baseline date when only secretaries and collectors were refreshed.
No missing operating figures may be filled with invented values.

Validation: run backend `go test ./...`, the `TestReviewedSnapshot`,
`TestReferenceRefresh`, `TestTVKPhoto` and `TestReviewedSpatial` store tests against
an isolated PostGIS database initialized by this branch, and frontend `ngc`/build.
Never load production dumps or run destructive test fixtures on a shared database.
The source report lists gaps; it is not evidence of production deployment.


## Second review: MPs, officer evidence and heritage

Run `prepare_remaining_snapshot.py CACHE` then `prepare_coverage_report.py CACHE`.
The second snapshot has its own transactional version so v1 installations receive
it once. It updates all 39 MPs and 12 confirmed postings, links police/forest heads
to department cards, and removes superseded HoPF/HoFF/wildlife-warden titles without
inventing their former holders’ next postings or retirement status. It does not
apply the 46 conflicting/undated HOD candidates or the 304 IAS master audit rows.
Existing uniquely matched IPS/IFS batch years are checked against the January lists;
no January posting or employment status is imported as current.

`reviewed-inputs/civil-identities-2026.json` is the reviewed professional-only
extraction of the MHA IPS Civil List 2026 (Tamil Nadu, printed pages 323–347) and
MoEFCC IFS Civil List 2026 (Tamil Nadu section), both as of 1 January. The PDFs are
linked and hashed in the snapshot. The extraction retains name and batch only;
no birth dates, home addresses, personal phone numbers or family details. Two IPS
names spanning PDF columns were manually resolved against their original rows:
Maheshwar Dayal (serial 17) and S. R. Senthil Kumar (serial 148). Re-extract and review
new editions rather than silently carrying these fixed identities into a new year.

Additional cache inputs: `sansad-members.raw`, `ips-list.raw`, `ifs-2026.raw`,
`police-hod.raw`, `forest-hod.raw`, `ias-rr.raw`, `ias-scs.raw`,
`forest-release-816.raw`, `tnpdcl-board.raw`, and `police-dgp.raw`. Each must have a
matching successful JSON-lines receipt in `fetch*.log` containing `key`, `url`,
`sha256` and `status`. Heritage receipts cover the site-specific URLs in
`heritagedata/review.go`, the Keeladi public JavaScript schedule and Pamban PIB
release. UNESCO reviews have explicit web-reader receipts without invented hashes.

Heritage is already a code-managed catalogue reconciled each boot. `VisitFor`
contains only four substantiated schedules; empty fields mean unverified, not free
or closed. The detail API exposes what was reviewed separately from its database
update timestamp. All other descriptions retain visible pending-review notices.
Include `TestRemaining` in the isolated database test selection above.

For deployed directories, current IAS postings target the unique official-baseline
identity when additional matches are recognisable legacy seed or unbatched
auto-generated aliases. Their historical records and links are retained. Unknown
aliases or conflicting real identities still abort the transaction; initial
placement and case alone never justify merging people.


## Third review: 15 November 2026 people data

`fetch_sources.py CACHE --date 2026-11-15 KEY=URL …` (and `--police` for all
units) retrieves official responses with curl's normal TLS validation and appends
a JSON-lines receipt (`key`, `url`, `sha256`, `status`, `bytes`) per request to
`CACHE/fetch-<date>.log`. A non-200, reset or truncated transfer is recorded with
an `error` and never written as a cache file. Then run
`prepare_refresh_2026_11.py CACHE` from the repository root.

Unlike the October snapshots, `reference-2026-11-15.json` contains only reviewed
*changes* with their October values. `ApplyNovemberReferenceRefresh` runs after
both October versions (it defers if they are absent) and applies each change as
compare-and-set: a secretary card, IAS posting or police row that no longer holds
the October value was edited since and is left alone. Police roster rows are
removed only when they exactly match an October row; officers added locally are
kept. No phones, e-mail or postal addresses are carried.

The preparer asserts that the cabinet, MLAs, MPs, collectors and constitutional
heads are unchanged; any difference stops the build for a manual review. Reviewed
decisions (which IAS identity a directory name maps to, spelling-only changes,
the Theni central-list/district-site conflict) are fixed in the script. The IAS
current-postings page truncated every response on 15 November, so the July
baseline was not re-verified and its date is unchanged. The owner-facing review
list is `docs/data-refresh/2026-11-change-list.md`. Cache keys: `ministers`,
`mlas`, `eci-35`, `eci-101`, `eci-home`, `sansad-members`, `heads`, `police-dgp`,
`secretaries`, `collectors`, `theni`, `ias-home`, `ias-scs`, `police`,
`police-org-<orgId>`. Add `TestReferenceRefreshNovember` to the isolated-database
test selection.

`db/init/production_restore.sql` (a June 2026 dump that pre-empted the code seeds
on fresh volumes) was removed; see the change list for what it held and why the
stale parts were not carried forward.
