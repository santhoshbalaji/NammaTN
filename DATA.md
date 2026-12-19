# Data sources, provenance &amp; licensing

NammaTN's **source code** is licensed under [AGPL-3.0](LICENSE). The **data**
bundled in or synced by this project is _not_ covered by that license — each
dataset keeps the terms of its original source. This document records where the
data comes from and how it may be used, so contributors and re-users stay on the
right side of those terms.

> **Principle:** official government websites (tn.gov.in and the relevant
> department/portal sites) are the authoritative source of truth. On any
> conflict, the official source wins, and our local copy is reconciled to match.

## Sources

| Data | Source | Terms / notes |
|------|--------|---------------|
| Districts, taluks, villages (jurisdiction) | [LGD — Local Government Directory](https://lgdirectory.gov.in/) | Government of India open data; attribute LGD. |
| District/taluk boundaries (GeoJSON for the map) | LGD sub-district polygons / [TNGIS](#) WFS | Government geospatial data; verify redistribution terms before reuse. |
| Revenue division ↔ taluk mapping | Wikipedia administrative tables | **CC BY-SA 4.0 — attribution + share-alike required.** |
| Assembly representatives | [Tamil Nadu Legislative Assembly](https://assembly.tn.gov.in/17thassembly_members.php), newer [ECI by-election results](https://results.eci.gov.in/ResultAcByeOct2026/candidateswise-S2235.htm) where applicable | October 2026 reviewed snapshot; candidate lists must never replace declared winners. |
| MLA photos and vacancies | [Tamil Nadu Legislative Assembly member roster](https://www.assembly.tn.gov.in/17thassembly/members.php) (229 seats: 227 roster photos + 2 [ECI by-election](https://results.eci.gov.in/ResultAcByeOct2026/candidateswise-S2235.htm) candidate photos) | Checked 4 November 2026. Same official source for every party; no party-published images. A photo shows only while the reviewed member holds the seat; seats the Assembly lists as vacant after a resignation show "Vacant" until a winner is on record. |
| Parliamentary representatives | [Digital Sansad current Lok Sabha members](https://sansad.in/ls/members) | All 39 Tamil Nadu sitting MPs reviewed 13 October 2026; individual biography links retained. |
| Ministers / Council of Ministers | tn.gov.in and official department sites | Government public information. |
| Department officers / HOD directory | tn.gov.in HOD directory | Government public information. |
| AIS officers (IAS/IPS/IFS) roster | Official rosters / department directories | Government public information. |
| Police units &amp; officers | [police.tn.gov.in](https://police.tn.gov.in) citizen-portal JSON API | Government public information. |
| Police stations, hospital/PHC/CHC locations, reservoirs, highways divisions and substations | [TNGIS public WFS](https://tngis.tn.gov.in/tngismaps/wfs?service=WFS&version=1.0.0&request=GetCapabilities) | Official reference layers retrieved 13 October 2026. Survey/observation dates unavailable. Existing OSM station data retains ODbL attribution. GIS points do not establish current operating status or live service levels. |
| Dated government delivery events | Individual DIPR releases linked from each event | Source-reported launches and orders; not independent outcome verification or blanket manifesto fulfilment. |
| Office locations (Collectorates, dept HQs) | Curated from official sources | Verify addresses against official listings. |
| Reviewed people-data refreshes (secretaries, collectors, MLAs, MPs, police rosters) | Official responses, hashed per retrieval; see `scripts/data-refresh/README.md` and `docs/data-refresh/` | Government public information. Names/designations only; contacts are fetched live, never stored. |
| District UDYAM registrations | [MSME / data.gov.in — district total](https://www.data.gov.in/resource/f8cd85a1-f9b8-4ff1-b195-9f75c10eb338), plus separate manufacturing-activity and services-activity resources | Government Open Data License — India; source snapshots have their own publication period. Activity datasets are independent and must not be added together. Live refresh requires a server-side data.gov.in API key. |
| District GDDP, manufacturing GVA and per-capita income | [Tamil Nadu Department of Economics and Statistics — District Income](https://www.des.tn.gov.in/en/node/346) | 2023–24 provisional, current prices. Original monetary unit is rupees lakh and is preserved in storage. |
| State registered factories, workers and persons engaged | [MoSPI — Annual Survey of Industries 2023–24, Volume I](https://www.mospi.gov.in/uploads/latestreleasesfiles/1759232761372-ASI%20Vol%20I%202023-24C-2.pdf) | Tamil Nadu statewide estimates: 40,121 factories, 2,475,675 workers and 2,984,439 persons engaged. NammaTN preserves the source definitions and does not manufacture district employment estimates from state totals. |
| SIPCOT industrial/commercial land availability | [SIPCOT land details](https://sipcot.tn.gov.in/portal/reports/landdetails) | Operational public table. Blank availability is unknown, not zero; park geometry is not implied by a district match. Verify reuse and GIS terms with SIPCOT. |
| Investment events and public MoUs | [Tamil Nadu DIPR press releases](https://dipr.tn.gov.in/) plus direct official registers and first-party company/operator filings | Each public fact requires reviewer acceptance and a registered `official` or `operator` source. Agreement status, implementation stage and evidence state remain separate; signing is not evidence of operation. |
| Secondary investment-event intake | [Vettri conclave report](https://www.newindianexpress.com/states/tamil-nadu/2026/Aug/13/tn-government-secures-over-rs-1-lakh-crore-in-investments-in-100-days-conclave-data) and [district/named-project follow-up](https://www.newindianexpress.com/states/tamil-nadu/2026/Aug/14/two-southern-districts-attract-rs-28337-crore-in-investments) | `derived` sources are stored only for private discovery, deduplication and reconciliation. Their aggregates, projects and status claims are not published until replaced or corroborated by reviewed official/first-party evidence. |

> The table is a living record — when you add or change a dataset, add a row
> with its source and license. If a source's terms are unclear, flag it in your
> PR rather than assuming reuse is permitted.

The [MLA photo attribution](public/mla-photos/README.md) records the image sources. For attribution corrections or takedown requests, email [contact@santhoshbalaji.cloud](mailto:contact@santhoshbalaji.cloud) with the affected image and source link.

## Reference review — 13 October 2026

The [machine-readable coverage report](public/data/reference-refresh-2026-10-13.json)
lists every civic module, source URL, response hash, reviewed coverage and remaining
gaps. Review date and database import date are separate from source publication,
survey and event dates. This is a **partial** freshness review, not a certification
that all pages are current.

The review covers 35 ministers, 234 Assembly constituencies, 40 secretariat entries,
38 collectors, 93 police units and five sourced delivery events. TNGIS supplied
1,315 police points, 2,621 hospital/PHC/CHC records, 1,872 substations, 90 reservoirs
and 45 highways divisions. These are source-record counts, not deduplicated or
independently verified counts of operational facilities.

All 39 sitting Lok Sabha MPs now use Digital Sansad records. Twelve further
postings have official confirmation: three IAS utility executives, DGP Mahesh Kumar
Aggarwal (police profile updated 12 October), and eight IFS roles in the 8 October
forest release. Department police/forest head cards follow those appointments.

IAS RR/SCS directories supplied 304 audit rows; national January civil lists
supplied 260 IPS and 116 IFS identities/batches. These are not current-posting
confirmations. The consolidated IAS endpoint remained incomplete. Undated HOD
listings conflict with other official evidence; 46 candidate postings remain in
the [officer source audit](public/data/officer-source-review-2026-10-13.json),
without overwriting appointments. Central Home/Agriculture and some agency
directories still await official confirmation of reported October transfers. Theni's district website supplied
its newer collector appointment. Missing source responses do not mean an office
or facility closed. Current beds, staff, operating hours, spending, mine status,
water storage and electricity performance need separate evidence.

Heritage has 44 reviewed site references across the 93-site catalogue. Gingee
now records its 2025 UNESCO inscription, and Pamban records the new bridge’s
6 April 2025 inauguration. Four published visiting schedules are retained;
unsupported hours and fees are suppressed elsewhere. Historical narratives
remain curated and site-specific pending reviews are visible.

The reviewed database changes run once per version in a transaction. Stable IDs,
citizen links and hospital operational fields are retained; subsequent live syncs
and administrator changes survive restarts. See
[refresh instructions](scripts/data-refresh/README.md).

## Attribution requirements

- **Wikipedia-derived content is CC BY-SA 4.0.** Any redistribution of that
  derived data (or a database built from it) must attribute Wikipedia and share
  derivatives under a compatible license. See
  <https://foundation.wikimedia.org/wiki/Policy:Terms_of_Use>.
- **Government data** is used for civic-awareness purposes. It is reproduced as a
  convenience; the official source remains authoritative.

## What is NOT in this repository

To respect privacy and source terms, the repo deliberately excludes:
- Real citizen reports or any personal data (PII).
- Large raw datasets — e.g. `data/lgd/LGD_Villages.parquet`,
  `data/geo/LGD_Subdistricts.parquet`, `villages-all.csv` (git-ignored). Only
  generated/derived CSVs needed to seed are kept.
- Database dumps and backups (the former `db/init/production_restore.sql` June-2026 dump was removed in the November 2026 refresh).

## Re-use checklist

Before redistributing data from this project:
1. Identify which dataset(s) you're using from the table above.
2. Honor each one's license (especially **CC BY-SA** attribution + share-alike).
3. Re-verify against the official source — data here may be stale.
4. Keep the "this is unofficial" disclaimer with any republished government data.

## Personal data, retention & your rights (DPDP Act 2023)

NammaTN stores personal data of registered users (email, display name, optional
phone/address and saved location) and the content they create (issue reports,
votes, follows). The operator acts as the **data fiduciary**.

**Data-principal rights** (self-service, from Profile → Privacy):

- **Right to access** — `GET /api/v1/me/data-export` returns a machine-readable
  JSON export of everything we hold about you (account, roles, reports, votes,
  follows, notifications, registered devices).
- **Right to erasure** — `DELETE /api/v1/me` erases your account. Your refresh
  tokens, votes, follows, notifications and registered devices are deleted; your
  **public civic reports are retained but fully anonymized** (the reporter link
  is removed and the stored reporter name scrubbed), because a resolved or
  in-progress grievance is a public-interest record.

**Retention.** Account/profile data lives for the lifetime of the account. Public
reports are retained indefinitely as civic records (anonymized on erasure).
Notifications and rate-limit counters are transient. Dead push tokens are pruned
automatically.

**Minimization & sensitive data.** Anonymous reports store no reporter link and
no IP; rate-limit and audit logs store only a salted **hash** of the client IP,
never the raw address, so anonymous reports cannot be re-identified from logs.
The most sensitive free-text (bribery payment method) is encrypted at rest when
`DATA_ENCRYPTION_KEY` is set. Women-safety reports are private by default and
excluded from all public exports.

**Breach notification.** Affected users and the Data Protection Board are notified
per the DPDP Act timelines in the event of a personal-data breach.
