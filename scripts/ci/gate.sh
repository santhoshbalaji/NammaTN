#!/usr/bin/env bash
# One required CI gate, run by .github/workflows/ci.yml:
#
#   scripts/ci/gate.sh frontend|backend|deps|secrets
#
# Env (set by the workflow; all optional, so it also runs on a laptop):
#   CI_EVENT   pull_request | push | schedule
#   CI_BEFORE  the commit before a push (empty = full history)
#
# SECURITY: every tool that runs code we did not write (npm install scripts,
# Angular, vitest, Go modules, govulncheck, OSV-Scanner, gitleaks) runs inside a
# throwaway container that sees ONLY the repository checkout (checked out with
# persist-credentials: false, so no token sits in .git/config). The runner's
# environment and home directory are never mounted or passed in. Pull-request
# runs carry no secrets and a read-only token that never reaches a container.
set -Eeuo pipefail

gate="${1:?usage: gate.sh frontend|backend|deps|secrets}"
root="$(git rev-parse --show-toplevel)"
cd "$root"

NODE_IMAGE="node:22-bookworm"
# Keep in sync with backend/Dockerfile.
GO_IMAGE="golang:1.26.12-bookworm"
NPM_VERSION="11.6.2"

# run IMAGE SCRIPT — run SCRIPT with bash in IMAGE, the checkout mounted at /src.
# Files the container creates are handed back to the runner user afterwards.
run() {
  local image="$1" script="$2"
  docker run --rm -e CI=true -e HOST_UID="$(id -u)" -e HOST_GID="$(id -g)" \
    -v "$root:/src" -w /src "$image" bash -Eeuo pipefail -c "
      git config --global --add safe.directory /src
      trap 'chown -R \"\$HOST_UID:\$HOST_GID\" /src' EXIT
      $script"
}

npm_ci="npm i -g --silent npm@$NPM_VERSION && npm ci --no-audit --no-fund"

case "$gate" in
  frontend)
    run "$NODE_IMAGE" "
      $npm_ci
      node scripts/ci/nginx-spa-routes.test.cjs
      npm run api:check
      npm run tokens:check
      node --test scripts/ui-lint/ui-lint.test.mjs
      npm run ui:lint
      npm run geo:check
      npm test
      npm run build"
    ;;
  backend)
    # Production compose must pin APP_ENV=production and pass the withheld-phone
    # key to the backend (runs on the runner: needs docker compose, not Go).
    bash scripts/ci/withheld-compose.test.sh
    run "$GO_IMAGE" "
      cd backend
      unformatted=\$(gofmt -l .)
      if [ -n \"\$unformatted\" ]; then echo \"These files need 'gofmt -w .':\"; echo \"\$unformatted\"; exit 1; fi
      go build ./...
      go vet ./...
      # Contract gate: routes match api/openapi.json; native clients only call
      # endpoints the spec defines.
      go test ./cmd/server/ -run 'TestRoutesMatchOpenAPISpec|TestNativeClientsCallKnownEndpoints'
      go test ./..."
    ;;
  deps)
    # Development dependencies execute during the production build, so high
    # severity build-tool findings block too.
    run "$NODE_IMAGE" "npm i -g --silent npm@$NPM_VERSION && npm audit --audit-level=high"
    run "$GO_IMAGE" "
      go install golang.org/x/vuln/cmd/govulncheck@v1.7.0
      (cd backend && govulncheck ./...)
      osv=\$(scripts/ci/tool.sh osv-scanner)
      \"\$osv\" scan --recursive ./"
    ;;
  secrets)
    # Scan the commits added by a pull request or push. Scan full history on
    # the weekly run or when the push's previous commit is unavailable.
    # The workflow checks out with fetch-depth: 0, so origin/main is present.
    range=""
    case "${CI_EVENT:-}" in
      pull_request)
        git rev-parse --verify --quiet refs/remotes/origin/main >/dev/null \
          || git fetch --quiet --no-tags origin "+refs/heads/main:refs/remotes/origin/main"
        range="origin/main..HEAD" ;;
      push)
        prev="${CI_BEFORE:-}"
        if [[ "$prev" =~ ^[0-9a-f]{40}$ ]] && [ "$prev" != 0000000000000000000000000000000000000000 ] \
           && git cat-file -e "$prev^{commit}" 2>/dev/null; then
          range="$prev..$(git rev-parse HEAD)"
        fi ;;
    esac
    log_opts=${range:-HEAD}
    history_ignore=""
    echo "gitleaks range: ${log_opts:-full history}"
    run "$GO_IMAGE" "
      gitleaks=\$(scripts/ci/tool.sh gitleaks)
      \"\$gitleaks\" git --config .gitleaks.toml --redact --no-banner $history_ignore ${log_opts:+--log-opts=$log_opts}"
    ;;
  *)
    echo "unknown gate '$gate'" >&2
    exit 2
    ;;
esac
echo "gate $gate: passed"
