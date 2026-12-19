# Tamil Nadu Police — official organisational structure

NammaTN models how Tamil Nadu Police is organised: who heads what, from the
State headquarters down to each police district, plus the wings and the
sanctioned strength. Citizens see it at **`/police/structure`**. Each unit has
its own page at `/police/structure/:slug`. Station, office and district pages
show a "Chain of command" panel.

## Source

| What | Source | Where |
|---|---|---|
| Structure, head ranks, posts, counts | **Police Policy Note 2026-27**, Home, Prohibition & Excise Department, Demand No. 22 — <https://cms.tn.gov.in/cms_migrated/document/docfiles/police_e_pn_2026_27.pdf> | Data to **31 Jul 2026**; retrieved 17 Nov 2026 |
| Sanctioned strength by rank (1,34,667) | same | printed pp. 4–5 (no "as on" date in the note) |
| 4 zones (IGP), 11 ranges (DIG), 37 districts + 2 railway districts (SP), 9 commissionerates | same | pp. 5–8 (zone/range/district table pp. 6–7) |
| 277 sub-divisions (ASP/DSP), station counts (2,050) | same | p. 8 |
| Greater Chennai / Tambaram / Avadi internals | same | pp. 23, 31–32, 36–37 |
| Wings, sub-units, head ranks | same | pp. 17–21, 53–219 (page per node in the dataset) |
| **Chart I** (DGP/HoPF → Law & Order + Police Head Quarters) and **Chart II** (units grouped as Law & Order, Intelligence, Crime, Field, Other Units, Training, Board / Corporation) | same | pp. 222–223 (images; read from PDF pages 225–226 — both fully legible) |
| Live offices + officers ("current head") | police.tn.gov.in DigiGov contact API (`/digigov/contactUs/getDistrict`), already synced into `police_units` / `police_officers` | sync time = "as of" |
| Official station lists per police district / city | `https://www.police.tn.gov.in/digigov/services/getPSListFromDistrict?distId=<ORGANIZATION_ID>` | snapshot 17 Nov 2026 |

Page numbers are the note's **printed** page numbers (PDF page = printed + 3).

## Model

Curated, embedded dataset: `backend/internal/policedata/structure_2026_27.json`
(119 nodes). Each node has `slug`, `name`, `kind`, `parent`, `page`, and where
published: `head_rank` (DGP / ADGP / IGP / DIG / SP / combos such as
`DGP/ADGP`), `head_title`, `abbr`, Chart II `group`, `summary`, `facts`
(label · value · page), `posts` (title · rank · sanctioned · page), the DigiGov
`digigov_org_ids` and the host `revenue_districts`.

Kinds: `state_hq`, `zone`, `range`, `district`, `commissionerate`,
`cp_district` (Avadi's two Law and Order districts), `railway_district`,
`wing`, `sub_wing`, `battalion`, `unit`.

Loaded every boot (`PoliceStore.EnsureStructureSchema` + `LoadStructure`,
idempotent upsert by slug, ids stable) into:

- `police_org_units` — the nodes (`parent_id`, `head_rank`, `head_title`,
  `chart_group`, `facts` JSONB, `revenue_district_id`, `source_page`, `note_year`).
- `police_org_posts` — sanctioned posts per node.
- `police_strength` — rank → sanctioned count, per note year.
- `police_units.org_unit_id` — live DigiGov office → node.
- `police_stations.org_unit_id`, `official_org_id`, `org_match_method` — station → its police district / commissionerate.

`policedata.ValidateStructure` (run on load and in tests) enforces one root,
known kinds/parents, no cycles, zone → range → district, and that the node
counts and strength total match the note.

API (public, read-only): `GET /api/v1/police/structure` (flat node list with
parent slugs, counts, current heads, strength, station counts, source) and
`GET /api/v1/police/structure/{slug}` (node + chain of command + children +
posts + mapped offices). In `backend/api/openapi.json`.

## Official vs mapped by us

**Official (from the note):** every node, its parent, its head rank/title,
posts, published figures, strength, station counts, Chart II grouping.

**Mapped by NammaTN (heuristics, re-run on boot and on the admin police sync):**

- **Offices → nodes** by DigiGov ORGANIZATION_ID listed per node in the
  dataset (districts incl. duplicate IDs, commissionerates, railway districts,
  and special units only where unambiguous: CB-CID ×6, ATS ×3, CSCID ×4,
  CSG-CID ×2, EOW, NIB-CID, Q Branch, SB-CID, OCIU, IPREC, SJ&HR, SCRB, FPB,
  Avadi CCB). Left unmapped on purpose: CCD I–III, Chennai PEW East/South/West,
  CWC, IS units, DSP sub-division offices, the "CHENNAI" district entry.
- **Stations → police district / commissionerate**, in order:
  1. `official_list` — exact name match (normalised: punctuation, station
     codes like "B-2", "Police Station" suffixes, AWPS) against the official
     station lists covering the station's revenue district; must hit exactly
     one official entry. Stores the official station org ID.
  2. `official_list_spelling` — same, folding transliteration variants
     (PATTY/PATTI, OO/U, EE/I, TH/T, doubled letters); still exactly one entry.
  3. `officer_roster` — all officers linked to the station belong to offices of one node.
  4. `revenue_district` — law-and-order / AWPS / traffic / outpost stations in a
     revenue district that no commissionerate shares. Chennai, Chengalpattu,
     Kanchipuram and Thiruvallur are excluded as a safeguard (Greater
     Chennai / Tambaram / Avadi may cover parts of them).
- **Current head**: shown only when an office mapped to the node lists a real
  officer in the head post — the exact "SUPERINTENDENT OF POLICE" for a
  district, "COMMISSIONER OF POLICE" for a city (else the single most senior
  officer in the head-rank band, e.g. one IGP in an IGP/DIG city), and for
  wings exactly one officer at the head rank. Two or more → "officer not
  published". Zones and ranges have no live office, so no named head.

## Match counts (prod-equivalent data, 17 Nov 2026)

| | Mapped | Total |
|---|---|---|
| DigiGov offices → node | 78 | 94 |
| Stations → node | 1,273 (79%) | 1,602 |
| · official_list | 842 | |
| · official_list_spelling | 152 | |
| · officer_roster | 34 | |
| · revenue_district | 245 | |
| Stations carrying an official station org ID | 994 | |
| Stations under a police district / a commissionerate | 1,151 / 122 | |
| Official stations in the snapshot | 1,604 (37 districts + 6 cities + 2 railway) | |
| Nodes with a named current head | 39 (32 police districts, 5 commissionerates, 2 railway districts) | 119 |

Unmapped: 329 stations, half of them in Chennai (165), where the Greater
Chennai, Tambaram and Avadi station lists come back empty from the official
API.

## Duplicate portal offices

`getDistrict` lists two organisations named ERODE, RAMANATHAPURAM, SIVAGANGAI,
THENI and THE NILGIRIS. The second ones (org IDs 70027258–70027262, created in
the same batch as 70027263 "COIMBATORE SJHR") have no official station list
and at most one officer: a Deputy Superintendent with no posting and, for two
of them, placeholder contacts. Their purpose isn't published. Rule
(`policedata.DuplicateUnits`, applied by `PoliceStore.HideDuplicateUnits` on
boot and after every sync, including after the station sync): offices with the
same name + unit type form a group. The office with the most officers (then
stations, then the lowest org ID) is shown. The rest keep their row and
official `org_id` but get `duplicate_of` + `hidden_reason`, and drop out of
listings, the sitemap, structure office lists and head picking. They are not
folded in, because live phone numbers are fetched per org ID.

## Station counts

- `/police/structure` → `stationsMapped` = distinct `police_stations` rows (the
  `/government/police` KPI, shown beside the note's official 2,050).
- Per office (`stationCount`) = stations mapped to the office's structure node,
  claimed only by the node's main office (most officers — the structure API's
  `officeId`). A district police and a city commissionerate in the same revenue
  district no longer both claim the district's stations. Offices not mapped to
  a territorial node show 0.

## Curated holders

A node may carry `holder` (name, title, `source_url`, `source_label`, `as_of`,
`seen`). It's used for posts the contact grid doesn't list.
`ValidateHolder` accepts only https government sources (police.tn.gov.in,
*.tn.gov.in, *.gov.in, *.nic.in). If a portal-derived head also exists: the
same person → the portal row (it links to the office); different people → the
more recent official record wins.

| Post | Holder | Source | As of / seen |
|---|---|---|---|
| DGP / Head of Police Force | Dr. Mahesh Kumar Aggarwal | <https://www.police.tn.gov.in/digigov/infoServices/getDGPDtls> (the DGP card on the police.tn.gov.in home page) | record updated 12 Oct 2026 · seen 17 Nov 2026 |

## What's missing

- **Sub-divisions (277) and circles**: the note gives only the count and no
  station → sub-division mapping, so they are not in the tree.
- **Named zone and range heads** (IGPs/DIGs), ADGP L&O and wing heads: the
  portal does not publish zone or range offices, and no official, dated source
  for those names was found, so those posts show "officer not published".
- **Greater Chennai / Tambaram / Avadi station lists**: `getPSListFromDistrict`
  returns none, so most Chennai-area stations are unmapped.
- **Head ranks not stated in the note**: Crime against Women and Children Wing
  (state level), Government Railway Police, Civil Defence & Home Guards,
  Technical Services, TNUSRB, Police Head Quarters and its four branches,
  Avadi's two Law and Order districts. Internal structure of the six
  IGP/DIG-level commissionerates is not published either.
- **Charts**: Charts I and II were fully readable; nothing is missing from
  them. Chart I shows only Law & Order and Police Head Quarters under the
  DGP/HoPF; finer reporting lines inside wings come from the text.
- **Tamil names** of units are not in the note; units show in English.

## Updating for the 2027-28 note

1. Download the new note from tn.gov.in (Home Department → Policy Notes) and
   extract text (`pdftotext -layout`); render the org-chart pages
   (`pdftoppm -r 200 -png`) and read them.
2. Copy `structure_2026_27.json` to `structure_2027_28.json`, update
   `source_url`, `note_year`, `data_to`, `retrieved`, every changed node,
   head rank, post, figure and **page number**. Keep slugs stable so links and
   mappings survive; remove nodes the note drops.
3. Point the `//go:embed` in `backend/internal/policedata/orgstructure.go` at
   the new file and update the year-specific assertions in
   `orgstructure_test.go` (counts, strength total, head ranks), the
   "Police Policy Note 2026-27" strings in the UI/SEO (`police-structure.i18n.ts`,
   `page-meta.ts`, `seo_meta.go`, `translations.ts`).
4. Refresh the official station snapshot:
   `python3 -I scripts/police-structure/build_ps_snapshot.py` (run off the VPS).
5. `go test -count=1 ./internal/policedata/ ./internal/handler/ ./cmd/server/`,
   boot once and compare the logged match counts with the table above.
   `police_strength` keeps older years by `note_year`.
