# Street-accurate AC boundaries (offline dissolve)

The generalised TNGIS `assembly_constituency` layer is only ~10 vertices per seat, so
the portal maps would draw blocky boundaries. We instead **dissolve** each of the 234
Assembly Constituencies from its finest available TNGIS building blocks and ship the
result as an embedded snapshot that the backend boot-imports — because the **prod VPS
is firewalled from the TNGIS GeoServer**, so it can't build these live.

- **Urban seats** → union of **urban-local-body wards** (`Pm_Gati_Sakthi:ulb_ward_boundaries`,
  covers corporations + municipalities + town panchayats) and the corporation wards.
- **Rural seats** → union of **revenue villages** (`generic_viewer:revenue_villages`).
- Most seats: each ward/village is assigned to the AC it overlaps most and unioned,
  accepted only when the area matches the coarse outline (ratio ~1.0), rejecting
  mis-assignments/partial coverage.
- Border/mixed seats where that leaves the seat coarse (a few urban seats whose
  boundary wards mostly belong to a neighbour) instead union every ward AND village
  that is **majority-inside** the seat (>50% of its area within the coarse outline),
  which drops the spillover units and covers the seat cleanly.
- Coverage today: **all 234** seats detailed.

The snapshot is area-scaled simplified (`ST_SimplifyPreserveTopology`) so small urban
seats stay crisp and huge rural unions are trimmed — ~3 MB, imported by
`SpatialStore.ImportDetailedBoundarySnapshot` into `geom_detailed WHERE NULL`
(non-destructive; a live ward/village dissolve on a host that CAN reach TNGIS still wins).

## Regenerate

Run against the local dev DB (which has `assembly_constituencies` + `corporation_wards`),
from a machine that can reach TNGIS:

```sh
python3 scripts/detailed-boundaries/pull_tngis.py     # → /tmp/tngis/*.tsv  (~24k polygons)
bash    scripts/detailed-boundaries/dissolve.sh       # load → dissolve → write the snapshot
cd backend && go test ./internal/store/ -run TestDetailedBoundarySnapshotWellFormed
```

`dissolve.sh` honours `DB_CONTAINER` / `DB_USER` / `DB_NAME` (defaults match the local
`nammatn-portal-db` stack).
