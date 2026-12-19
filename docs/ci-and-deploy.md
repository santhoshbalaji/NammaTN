# Continuous integration

[CI](../.github/workflows/ci.yml) runs on GitHub-hosted `ubuntu-latest` with a
read-only token and no repository secrets. Branch protection requires the
**CI gates** check on pull requests into `main`. Pushes to `main` run the same
four gates on the resulting commit. A newer push to a pull request cancels
that PR's older run.

| Gate | Runs |
|---|---|
| Backend | gofmt, `go build`, `go vet`, API contract tests, `go test ./...` |
| Frontend | `npm ci`, nginx route allowlist, API-client drift, design tokens, UI lint, GeoJSON validation, unit tests, production build |
| Dependency Security | `npm audit --audit-level=high`, govulncheck, pinned and checksum-verified OSV-Scanner |
| Secret Scan | Pinned and checksum-verified gitleaks across the PR or push commit range |

The weekly run (Monday 03:23 UTC) runs dependency and full-history secret
scans in repositories owned by `santhoshbalaji`. On a push, the secret scan
uses the previous commit through the pushed head. It scans full history if the
previous commit is unavailable. Each applicable gate runs even if an earlier
gate fails.

Run an individual gate with Docker from a local checkout:

```sh
scripts/ci/gate.sh backend
scripts/ci/gate.sh frontend
scripts/ci/gate.sh deps
scripts/ci/gate.sh secrets
```

The gate script runs the tools in containers that mount the checkout. GitHub
Actions checks out the repository with credential persistence disabled and
keeps its token outside those containers.

Pull requests also check that each non-merge commit carries a DCO sign-off.
See [Contributing](../CONTRIBUTING.md#sign-your-commits-dco).
