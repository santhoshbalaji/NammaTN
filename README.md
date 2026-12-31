# NammaTN · நம்ம தமிழ்நாடு

**A citizen-built civic platform for Tamil Nadu — report and track public grievances, and follow government transparency data, from districts down to villages.**

[![CI](https://github.com/santhoshbalaji/NammaTN/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/santhoshbalaji/NammaTN/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](LICENSE)
[![Code of Conduct](https://img.shields.io/badge/Contributor%20Covenant-2.1-purple.svg)](CODE_OF_CONDUCT.md)
![Status: early / active development](https://img.shields.io/badge/status-early%20development-orange.svg)

> [!IMPORTANT]
> **NammaTN is an independent, non-profit, citizen-built project. It is NOT affiliated with, operated by, or endorsed by the Government of Tamil Nadu or any government body.** Data shown is aggregated from public sources for civic-awareness purposes and may be incomplete or out of date. Grievances filed here are **not** automatically transmitted to any authority — see the in-app [Disclaimer](src/app/pages/legal) and the [Disclaimer](#disclaimer) section below.

---

## What is this?

NammaTN has two goals:

1. **Citizen grievance tracking** — let residents report local civic issues (potholes, water, power, sanitation, bribery demands, …), track their status, and have the community corroborate them. Issues are verified by **community peer-verification**, not government officers.
2. **Government transparency** — make Tamil Nadu's public administration easier to understand: who the ministers and officers are, how departments are structured, and (over time) how stated promises compare against achievements by sector.

All of this is layered on an accurate **administrative + revenue-jurisdiction backbone** (districts → revenue divisions → taluks → villages) so reports and data can be tied to real places.

## Features

### Report &amp; track issues
- File a civic grievance with category, location (GPS-assisted), and photos *(uploaded images are EXIF-stripped for privacy)*.
- **Anonymous reporting** and a **bribery-report** flow for sensitive cases.
- **Escalation** path for unresolved issues.
- **Community peer-verification:** 3 confirmations → *Verified*; the reporter marks it fixed → 3 more confirmations → *Verified Fixed*. Disputes are allowed.
- Public issues board and per-issue detail pages.

### Government hub
- **Ministers** and the Council of Ministers.
- **Departments** org structure with post-holders.
- **AIS officers** roster (IAS · IPS · IFS, TN cadre) mapped to their posts.
- **Police** directory (district / city / special units and officers).
- **Office locations** — Collectorates, department HQs, Tahsildar offices.

### Tamil Nadu reference
- **District profiles** (demographics, economy, elected representatives — MLAs/MPs).
- **Revenue-jurisdiction explorer** with an interactive **SVG choropleth map** (no external map tiles): drill District → revenue division → taluk → villages.

### Platform
- **Bilingual UI** — English / தமிழ் (signal-based i18n, language preference persisted).
- **Authentication** — citizen sign-in (incl. Google OAuth) + email/password; role-based access (`user`, `admin`); JWT access + refresh; bcrypt passwords.
- **Privacy-first** — data minimisation, cookieless visitor counting (stores zero PII), legal pages (Privacy / Terms / Disclaimer).
- **Admin console** for moderation and live data sync.

## Tech stack

| Layer | Technology |
|-------|------------|
| Frontend | Angular 22.3, Tailwind CSS 4, d3-geo, Lucide icons |
| Backend | Go 1.26.12, [chi](https://github.com/go-chi/chi) router, pgx |
| Database | PostgreSQL 16 (+ PostGIS) |
| Auth | JWT (access + refresh), bcrypt, Google OAuth |
| DevOps | Docker, Docker Compose, GitHub Actions, GHCR |

## Architecture

```mermaid
flowchart LR
  Browser[Angular app :4200]
  API[Go API :8080]
  DB[(PostgreSQL + PostGIS :5432)]

  Browser -->|/api proxy| API
  API --> DB
```

## Quick start

### Prerequisites
- [Node.js](https://nodejs.org/) 22.22.3+ on the Node 22 line and npm
- [Docker](https://www.docker.com/) and Docker Compose
- [Go 1.26.12+](https://go.dev/) (optional — only to run the backend outside Docker)

### 1. Configure environment
```bash
cp .env.example .env
# Edit .env — at minimum set a JWT secret and admin password for any real use.
```

### 2. Start database + API
```bash
docker compose up -d --build
```
This starts PostgreSQL (schema from `db/init/`) and the Go backend on port **8080**.

### 3. Seed reference data (first time)
```bash
FORCE_SEED=true docker compose --profile seed run --rm seed
```

### 4. Start the frontend
```bash
npm ci
npm start
```
Open <http://localhost:4200>. Requests to `/api/*` are proxied to the backend (`proxy.conf.json`).

### Default admin account
| Field | Default |
|-------|---------|
| Email | `admin@example.com` |
| Password | `admin123` |

Set `ADMIN_EMAIL` / `ADMIN_PASSWORD` in `.env` **before** the first `docker compose up`. In production the server refuses to start with default/weak secrets — see `.env.example`.

## Deployment and self-hosting

The frontend and backend images are built and published by this repository's own CI, from public commits on `main` whose gates pass. The live site is deployed from those images by a private operations repository. See the [self-hosting guide](docs/self-hosting.md) to run your own instance.

## Configuration

See [`.env.example`](.env.example) for all variables. Key ones:

| Variable | Purpose |
|----------|---------|
| `APP_ENV` | `development` (default) or `production` (enforces strong secrets, no CORS `*`) |
| `JWT_SECRET` | JWT signing key — must be a long random string in production |
| `POSTGRES_*` | Database credentials and port |
| `CORS_ORIGINS` | Allowed frontend origin(s) |
| `ADMIN_EMAIL` / `ADMIN_PASSWORD` | Bootstrap admin user |
| `ALLOW_REGISTRATION` | Enable/disable public signup |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID for citizen sign-in |

## Project structure

```
.
├── src/app/                 # Angular application
│   ├── core/                # Auth, API clients, services, interceptor
│   ├── layout/              # App shell (nav, footer)
│   └── pages/               # Issues, report, government hub, districts, map, admin, legal …
├── backend/
│   ├── cmd/server/          # HTTP API entrypoint
│   ├── cmd/seed/            # Reference-data seeder
│   ├── cmd/synctngis/       # TNGIS boundary sync
│   └── internal/            # Handlers, stores, auth, data sync
├── db/init/                 # PostgreSQL schema / migrations
├── data/                    # Seed CSV / JSON sources
├── public/geo/              # District & taluk GeoJSON for the map
├── scripts/                 # Data export / mapping utilities
└── docker-compose*.yml
```

## Data sources &amp; licensing

This project aggregates **public** government and open data. The source code is licensed under AGPL-3.0, but **the bundled data carries its own terms** — see **[DATA.md](DATA.md)** for provenance and attribution (e.g. some derived data is from Wikipedia under CC BY-SA and requires attribution). On any conflict, the official source (tn.gov.in / department sites) is treated as the source of truth.

## Contributing

Contributions are welcome! Please read:
- **[CONTRIBUTING.md](CONTRIBUTING.md)** — setup, branch/commit conventions, and the PR process.
- **[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)** — community expectations.

By contributing, you agree your contributions are licensed under the project's AGPL-3.0 license.

## Security

Found a vulnerability? **Please do not open a public issue.** See **[SECURITY.md](SECURITY.md)** for private reporting. This app handles citizen data, so responsible disclosure matters.

## License

Copyright (C) 2026 Santhosh Balaji S.

This program is free software: you can redistribute it and/or modify it under the terms of the **GNU Affero General Public License v3.0** as published by the Free Software Foundation. See [LICENSE](LICENSE).

It is distributed in the hope that it will be useful, but **WITHOUT ANY WARRANTY**; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.

> AGPL-3.0 includes a **network-use clause**: if you run a modified version of NammaTN as a network service, you must offer its source code to your users.

> ℹ️ The code license does **not** relicense third-party data bundled with this repo. See [DATA.md](DATA.md).

## Disclaimer

NammaTN is an independent civic-tech project provided "as is" for public-awareness purposes. It is not an official government service. Reports submitted here are **not** automatically forwarded to any authority. Data may be inaccurate, incomplete, or outdated; verify anything important against official sources before relying on it.
