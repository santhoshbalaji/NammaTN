# Security Policy

NammaTN handles citizen data, authentication, and sensitive reports (including
anonymous and bribery reports). We take security seriously and appreciate
responsible disclosure.

## Reporting a vulnerability

**Please do _not_ open a public GitHub issue, pull request, or discussion for a
security vulnerability.** Public disclosure before a fix puts users at risk.

Instead, report it privately:

1. **Preferred:** Use GitHub's private vulnerability reporting →
   [**Report a vulnerability**](https://github.com/santhoshbalaji/NammaTN/security/advisories/new).
2. Alternatively, email [contact@santhoshbalaji.cloud](mailto:contact@santhoshbalaji.cloud).

Please include:
- A description of the issue and its impact.
- Steps to reproduce (proof-of-concept if possible).
- Affected component/version (frontend, backend, deployment) and any relevant config.

### What to expect
- We aim to **acknowledge** your report within a few days.
- We'll keep you updated on remediation and coordinate a disclosure timeline.
- With your permission, we're happy to credit you once a fix ships.

## Scope

In scope (this repository):
- The Angular frontend, the Go backend/API, and the Docker deployment config in this repo.
- Auth (JWT, OAuth, sessions), access control, data exposure, injection, SSRF, and similar.

Out of scope:
- The official Tamil Nadu government websites and APIs that this project reads from. **Do not test, scan, or attack `*.tn.gov.in` or any government system.** Report only issues in *this* project's code.
- Findings that require physical access, a compromised maintainer machine, or social engineering.
- Volumetric DoS / load testing against any live deployment.

## Handling sensitive data responsibly

If you discover exposed personal data (citizen reports, emails, locations) while
investigating, **do not download, store, or share it.** Note how you found it
and report it privately so we can close the gap.

## Good practice for operators (self-hosters)

If you deploy NammaTN:
- Set a strong random `JWT_SECRET` and a unique `ADMIN_PASSWORD`; run with `APP_ENV=production` (the server refuses weak/default secrets in production).
- Restrict `CORS_ORIGINS` to your real frontend origin (no `*`).
- Serve only over HTTPS; keep `COOKIE_SECURE=true`.
- Keep dependencies patched (Dependabot is enabled in this repo).
- Never commit your `.env` or database dumps.

Thank you for helping keep NammaTN and its users safe. 🙏
