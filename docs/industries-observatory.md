# Industries & Investment Observatory

Implementation status: public beta controlled by the `industriesObservatory` feature flag, enabled by default with a remote kill switch. The public page is `/industries`; the admin-only evidence desk is `/admin/industries`.

The observatory is an evidence register, not a single mutable spreadsheet. It answers three different questions without collapsing them into one misleading status:

1. What was agreed (`agreement_status`).
2. How far the project has progressed (`project_stage`, derived from dated milestones).
3. Whether NammaTN has reviewed the evidence (`verification_state`).

A signed MoU is therefore never displayed as an operating business unless a later, sourced milestone establishes operations.

## Current starter coverage

| Surface | Starter snapshot | Important limitation |
|---|---|---|
| Business registrations | 38-district UDYAM totals plus separately published manufacturing-activity and services-activity snapshots | Activity snapshots must not be added together. Registration is not employment. |
| District economy | DES 2023–24 provisional current-price GDDP, manufacturing GVA and per-capita income for 38 districts | Values retain their period, unit and provisional flag. |
| Factory employment | MoSPI ASI 2023–24: 40,121 factories, 2,475,675 workers and 2,984,439 persons engaged | Statewide only. The exact ASI definitions are retained and no synthetic district allocation is made. |
| Industrial land | 62 SIPCOT table rows captured on 13 August 2026 | District joins are available; reviewed park geometry is not yet available. Blank availability remains unknown. |
| MoUs | Three reviewed records from DIPR Press Release No. 1396 | Commitment figures are not realized investment. Current implementation stages remain “not published” until later evidence. |
| Vettri Tamil Nadu Investment Conclave 2026 | Concluded event shell plus seven named projects staged privately for reconciliation | No conclave count, investment, jobs or district breakdown is public until an official agreement register or first-party filing is reviewed. Secondary reporting is intake material only. |

The authoritative source and reuse notes for each dataset are recorded in [`DATA.md`](../DATA.md).

## Data model

```mermaid
erDiagram
  INDUSTRY_SOURCES ||--o{ INDUSTRY_SYNC_RUNS : records
  INDUSTRY_SOURCES ||--o{ INDUSTRY_DISTRICT_METRICS : supports
  INDUSTRY_SOURCES ||--o{ INDUSTRY_STATE_METRICS : supports
  DISTRICTS ||--o{ INDUSTRY_DISTRICT_METRICS : measures
  DISTRICTS ||--o{ INDUSTRIAL_SITES : contains
  INVESTMENT_EVENTS ||--o{ INVESTMENT_MOUS : groups
  INVESTMENT_EVENTS ||--o| INVESTMENT_EVENT_REPORTED_SUMMARIES : reports
  INVESTMENT_EVENTS ||--o{ INVESTMENT_EVENT_BREAKDOWNS : analyses
  INVESTMENT_MOUS ||--o{ INVESTMENT_MOU_PARTIES : names
  INVESTMENT_MOUS }o--o{ DISTRICTS : located_in
  INVESTMENT_MOUS ||--o{ INVESTMENT_MILESTONES : progresses_through
  INVESTMENT_MOUS ||--o{ INVESTMENT_CONSTRAINTS : may_have
  DISTRICTS ||--o{ INVESTMENT_CONSTRAINTS : may_have
  INDUSTRY_SOURCES ||--o{ INDUSTRY_INGESTION_CANDIDATES : produces
```

Key design decisions:

- District joins use LGD code, never display-name matching at query time.
- Source-owned metric rows are idempotently upserted by district, source, metric and period.
- Investment amounts and jobs are nullable. Missing means “not published,” not zero.
- Parties and districts are many-to-many because an agreement may involve multiple companies and locations.
- Event totals and breakdowns are separate from accepted MoU rows and are public only when backed by reviewed official or first-party evidence. A media-reported count cannot inflate or appear beside verified agreement, investment, job or district totals.
- Milestones are append-only evidence records; the current `project_stage` is a query-friendly projection of the latest accepted update.
- Constraints can be attached to a district, an MoU, or both and have independent severity, status, owner and public visibility.
- `industry_ingestion_candidates` is the automation boundary. Importers may write candidates; only an admin review may publish an MoU.

The schema is in [`db/init/019_industries.sql`](../db/init/019_industries.sql). The backend also calls `EnsureSchema` so an existing development database receives the new tables without recreating its volume.

## Vettri / same-day event workflow

1. In **Industries Data Desk → Event capture**, save the event shell. Unverified figures remain private; the public card shows no numeric zero or media-derived aggregate in their place.
2. Register the official press release, signed-agreement register, or department document under **Source register**.
3. Paste or upload the event CSV. Re-importing a row with the same `source_key + external_ref` updates the pending candidate rather than duplicating it.
4. In **Evidence review**, check the named company, investment, jobs, district LGD codes, date and source. Accept or reject with a reviewer note.
5. When later evidence appears, append a milestone under **Project progress**. Never overwrite the signing record to imply delivery.
6. Record blockers or improvement areas under **Issues & gaps**, linked to the relevant district/project.

The CSV contract is:

```text
external_ref,title,company,sector,event_slug,signed_on,agreement_status,project_stage,committed_investment_crore,committed_jobs,district_lgd_codes,source_key,source_url,evidence_note,status_as_of
```

Rules:

- Required values: `external_ref`, `title`, `company`, `source_key`, `evidence_note`.
- Multiple companies or LGD codes use `|`.
- Dates use `YYYY-MM-DD`.
- Blank investment/jobs stay unknown; negative values are rejected.
- If `project_stage` is blank it becomes `status_not_published`, never `operations`.
- Invalid LGD codes, dates and numeric values fail the whole upload with a line number.

The same admin endpoint accepts a JSON candidate batch, so a future document extractor or department integration can use the review queue without bypassing governance:

```json
{
  "items": [
    {
      "sourceKey": "official-event-source",
      "entityType": "mou",
      "externalRef": "event-2026-001",
      "dedupeKey": "extractor:event-2026-001",
      "payload": {
        "title": "Agreement title",
        "companyNames": ["Company name"],
        "projectStage": "status_not_published",
        "evidenceNote": "What the official document explicitly establishes"
      },
      "confidence": 0.92
    }
  ]
}
```

An automated extractor must not call the review endpoint. Candidate generation and publication remain separate permissions. Candidate acceptance also fails closed unless the linked registered source is `official` or `operator`.

## Publication evidence policy

The public API applies the same rule to district metrics, state totals, industrial sites, events, MoUs, milestones and issues:

- `official`: government department, statutory publication or official open-data resource — eligible after review.
- `operator`: first-party public disclosure from the project/company or public industrial-estate operator — eligible after review, with scope stated precisely.
- `derived`: media, research summary, extraction or analyst calculation — private discovery/reconciliation only; never sufficient for public publication.

Every publishable source records its publisher, direct URL, source kind, dataset/report date, methodology, period and unit. Missing values stay missing; zeros are used only when the source explicitly represents zero. Agreement signing, project implementation and operations require separate dated evidence.

## Automated source refresh

Two live importers are implemented:

- UDYAM district totals/manufacturing activity/services activity through data.gov.in. Set `DATA_GOV_IN_API_KEY` only on the backend/job environment.
- SIPCOT land availability from the official public table. The parser fails closed when it sees fewer than 40 valid rows, which surfaces upstream layout changes instead of deleting the current snapshot.

Run directly from `backend`:

```bash
go run ./cmd/syncindustries -source all
go run ./cmd/syncindustries -source udyam
go run ./cmd/syncindustries -source sipcot
```

Run as a one-shot Compose job:

```bash
INDUSTRY_SYNC_SOURCE=sipcot docker compose --profile industries run --rm syncindustries
```

On production, include the production overlay to preserve the production service definitions:

```bash
INDUSTRY_SYNC_SOURCE=udyam docker compose \
  -f docker-compose.yml -f docker-compose.prod.yml \
  --profile industries run --rm syncindustries
```

A reasonable initial schedule is weekly for SIPCOT and monthly for UDYAM. `industry_sync_runs` retains start/end time, checksum, row counts, status and errors for an operations screen or alerting integration. Schedule the job with the deployment platform’s cron/systemd/Kubernetes mechanism; do not run a scheduler inside every API replica.

## API surfaces

Public read endpoints:

- `GET /api/v1/industries/overview`
- `GET /api/v1/industries/districts`
- `GET /api/v1/industries/mous`
- `GET /api/v1/industries/events`
- `GET /api/v1/industries/sites`
- `GET /api/v1/industries/constraints`
- `GET /api/v1/industries/sources`

Admin endpoints:

- Candidate list/import/review under `/api/v1/admin/industries/candidates`
- Event and source upserts
- MoU milestone append
- Constraint creation
- UDYAM and SIPCOT manual sync triggers

The OpenAPI contract generates matching TypeScript, Swift and Kotlin route constants.

## Rollout and remaining evidence gaps

- `industriesObservatory` is enabled by default for the public beta. Set it to false through `APP_FEATURE_FLAGS` if the module must be withdrawn without a rebuild.
- Obtain an official Vettri Conclave agreement register. Media-derived aggregates and seven named extracted rows remain private review material and do not appear in public totals.
- Acquire a reviewed district employment dataset; do not derive district employment from statewide ASI.
- Add reviewed district major-industry classifications. Current fields intentionally show “source pending” rather than guessing from UDYAM counts.
- Obtain SIPCOT estate point/polygon data and document reuse terms before enabling park-level proximity analysis.
- Add a DIPR/document watcher only as a candidate producer, with alerts for pending review and parser failures.
