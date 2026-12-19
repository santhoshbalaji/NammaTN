# Contributing to NammaTN

First off — thank you! NammaTN is a non-profit, citizen-built civic project, and contributions of all kinds (code, data corrections, translations, docs, bug reports) are welcome.

By participating, you agree to abide by our [Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to contribute

- 🐛 **Report a bug** — open a [bug report](https://github.com/santhoshbalaji/NammaTN/issues/new/choose).
- 💡 **Suggest a feature** — open a feature request and describe the civic problem it solves.
- 🌐 **Translations** — improve the English/தமிழ் strings.
- 🗂️ **Data corrections** — flag wrong/outdated officer, district, or jurisdiction data (cite the official source).
- 🔧 **Code** — pick up an open issue. For anything large, please open an issue to discuss first so we don't duplicate work.

> 🔒 **Security issues are different** — do **not** open a public issue. Follow [SECURITY.md](SECURITY.md).

## Development setup

See the [Quick start](README.md#quick-start) in the README. In short:

```bash
cp .env.example .env          # never commit your .env
docker compose up -d --build  # Postgres + Go API on :8080
npm ci && npm start      # Angular dev server on :4200
```

- **Frontend:** Angular 22.3 and Tailwind CSS 4. Use Node 22.22.3+ on the Node 22 line used by CI and the frontend image. Run `npm run ui:lint` for UI changes.
- **Backend:** Go 1.26.12 in `backend/`. Run `go fmt ./...` and `go vet ./...` before pushing.

## Branching &amp; commits

- Branch off `main`: `feat/<short-name>`, `fix/<short-name>`, `docs/<short-name>`.
- We use **[Conventional Commits](https://www.conventionalcommits.org/)** — e.g. `feat: add bribery report flow`, `fix: correct Kanniyakumari name normalization`, `chore: bump deps`.
- Keep commits focused; write a clear body explaining *why*.

### Sign your commits (DCO)

Changes to workflows, CI scripts, or export tooling need maintainer review.

Contributions must be made under the [Developer Certificate of Origin](https://developercertificate.org/). Add a sign-off line to each commit:

```bash
git commit -s -m "feat: ..."
```

This appends `Signed-off-by: Your Name <you@example.com>`. Every non-merge commit needs a well-formed sign-off with the commit author's email (case-insensitive). Use one identity per trailer. If you are committing someone else's work, preserve their sign-off. Signing off certifies that you have the right to submit the change under the project's [AGPL-3.0](LICENSE). Sign off yourself when you use AI assistance. The project uses the DCO and does not require a contributor license agreement. Pull requests that Dependabot opens from this repository are exempt, because Dependabot cannot sign off.

Use `git commit -s --amend` to add a missing sign-off to your latest commit, or `git rebase --signoff origin/main` to sign off your own commits in the branch. Only sign off work you can certify under the DCO.

## Pull request process

1. Fork, branch, and make your change.
2. Make sure it **builds** and existing checks pass:
   ```bash
   npm run build              # frontend
   cd backend && go build ./... && go vet ./...
   ```
3. Update docs (README / DATA.md / `.env.example`) if behavior or config changed.
4. Open a PR against `main` and fill in the PR template. Link the issue it closes.
5. A maintainer will review. Please be responsive to feedback; CI must be green before merge.

## Ground rules for this project

Because NammaTN deals with public administration and citizen data, a few extra rules:

- 🚫 **Never commit real personal data (PII).** No real citizen reports, names, phone numbers, emails, or database dumps. Use synthetic/example data only.
- 🚫 **Never commit secrets.** No `.env`, API keys, tokens, SSH keys, or DB credentials. They're git-ignored — keep it that way.
- 🏛️ **Don't imply official status.** Don't add UI, copy, or assets that suggest NammaTN is an official government service. **Do not add the State Emblem of India or other protected government insignia** (their use is legally restricted).
- 📚 **Cite sources for data.** When adding/correcting reference data, link the authoritative source (tn.gov.in, the relevant department, LGD, etc.). The official source wins on conflict.
- ♿ **Keep it accessible and bilingual.** New user-facing strings should be added to both English and Tamil dictionaries.

## Questions?

Open a [discussion](https://github.com/santhoshbalaji/NammaTN/discussions). Thanks for helping make Tamil Nadu's civic data more open! 🙏
