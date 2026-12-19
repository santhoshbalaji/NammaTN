# Ward boundaries (offline snapshot)

Builds `backend/internal/store/ward_boundaries_snapshot.json` — the ward
jurisdiction layer the backend boot-imports into `local_bodies`, because the
**prod VPS is firewalled from the TNGIS GeoServer** and can't fetch it live.

Two TNGIS WFS layers are merged per urban local body (ULB):

- **`generic_viewer:urban_local_bodies`** (authoritative — LGD codes, zones,
  population): all 25 corporations ward-by-ward (incl. Chennai's 200 GCC
  wards) + ~49 more ULBs with wards, and a single **outline** polygon for each
  of the remaining ~570 towns.
- **`Pm_Gati_Sakthi:ulb_ward_boundaries`**: fills per-ward detail for ~20 ULBs
  the first layer only outlines (Karur, Sivakasi, Namakkal, Virudhunagar …).
  The layer has no district column and unreliable names ("Palani ",
  "KRISHNAGIRI"), so each PGS ward is assigned to the ULB outline it overlaps
  most instead of by name.

Result: **649 ULB outlines + ~3,000 ward polygons across 76 ULBs**, simplified
(wards ~9 m, outlines ~17 m tolerance, 5-decimal coords) to ~3.5 MB.

The import (`LocalBodyStore.ImportWardSnapshot`) matches every ULB onto the
existing registry (LGD → normalised name → spatially, which pairs TNGIS
"Chennai" with the seeded "Greater Chennai Corporation"), fill-only so a live
TNGIS sync always wins, then upserts each ward as a `kind='ward'` row under its
parent. Outlines also upgrade local-body issue routing to true containment for
every town. `TestWardSnapshotWellFormed` guards the bundled JSON.

## Regenerate

From a machine that can reach TNGIS, against the local dev DB (only scratch
`ws_*` tables are touched; honours `DB_CONTAINER` / `DB_USER` / `DB_NAME`):

```sh
python3 scripts/ward-boundaries/pull_tngis.py   # → /tmp/tngis/{ulb_full,pgs_wards}.tsv
bash    scripts/ward-boundaries/build.sh        # load → merge → export the snapshot
cd backend && go test ./internal/store/ -run TestWardSnapshotWellFormed -count=1
```
