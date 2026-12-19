#!/usr/bin/env bash
set -euo pipefail
checker="$(cd "$(dirname "$0")" && pwd)/dco-check.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git init -q -b main "$tmp"
cd "$tmp"
git config user.name 'Example Contributor'
git config user.email contributor@example.org
git commit -q --allow-empty -m base
git update-ref refs/remotes/origin/main HEAD
base=$(git rev-parse HEAD)

git commit -q --allow-empty -s -m 'signed by author'
git commit -q --allow-empty --author 'Another Author <author@example.org>' -m subject \
  -m $'Signed-off-by: Example Contributor <contributor@example.org>\nSigned-off-by: Another Author <AUTHOR@example.org>'
git checkout -qb branch
git commit -q --allow-empty -s -m 'signed on branch'
git checkout -q main
git merge -q --no-ff branch -m 'unsigned merge'
CI_EVENT=pull_request DCO_BASE_SHA="$base" "$checker"
"$checker"
signed_head=$(git rev-parse HEAD)

expect_rejection() {
  if CI_EVENT=pull_request DCO_BASE_SHA="$base" "$checker" 2>/dev/null; then
    echo 'Accepted an invalid sign-off' >&2
    exit 1
  fi
  CI_EVENT=push "$checker"
  DCO_HEAD_SHA="$signed_head" CI_EVENT=pull_request "$checker"
  git reset --quiet --hard "$signed_head"
}

git commit -q --allow-empty -s --author 'Another Author <author@example.org>' -m 'signed by committer'
expect_rejection
git commit -q --allow-empty --author 'dependabot[bot] <49699333+dependabot[bot]@users.noreply.github.com>' -m 'unsigned bot'
expect_rejection

for message in 'Signed-off-by: Other <other@example.org>' \
  'Signed-off-by: <contributor@example.org>' \
  'Signed-off-by: Example <contributor@example.org> suffix' \
  'Signed-off-by: Other <other@example.org> Example <contributor@example.org>' \
  'Signed-off-by: Other other@example.org, Example <contributor@example.org>' \
  'Signed-off-by: Example <contributor@example>' \
  'Signed-off-by: Example <contributor@-example.org>' \
  'Signed-off-by: Example <.contributor@example.org>' \
  'Signed-off-by: Example <contributor@example..org>' \
  $'Signed-off-by: Example <contributor@example.org>\n continuation' \
  $'Signed-off-by: Example <contributor@example.org>\nSigned-off-by: <other@example.org>' \
  $'Signed-off-by: Example <contributor@example.org>\nSigned-off-by: Other <other@example>' \
  $'Signed-off-by: Example <contributor@example.org>\n\nThis belongs to the body.'; do
  git commit -q --allow-empty -m subject -m "$message"
  expect_rejection
done
echo 'DCO tests passed'
