#!/usr/bin/env bash
set -euo pipefail

case "${CI_EVENT:-pull_request}" in
  pull_request) ;;
  *) exit 0 ;;
esac

base="${DCO_BASE_SHA:-refs/remotes/origin/main}"
head="${DCO_HEAD_SHA:-HEAD}"
base=$(git rev-parse --verify --quiet --end-of-options "$base^{commit}")
head=$(git rev-parse --verify --quiet --end-of-options "$head^{commit}")
commits=$(git rev-list --no-merges "$base..$head")
export LC_ALL=C
shopt -s nocasematch
local_atom="[A-Za-z0-9!#\$%&'*+/=?^_\`{|}~-]+"
domain_label='[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?'
email="$local_atom(\\.$local_atom)*@$domain_label(\\.$domain_label)+"
trailer="^Signed-off-by:[[:blank:]]+[^<>@[:cntrl:]]*[^<>@[:space:]]+[[:blank:]]+<($email)>[[:blank:]]*$"
failed=0
for commit in $commits; do
  author=$(git show -s --format=%ae "$commit")
  signoffs=$(git show -s --format='%(trailers:key=Signed-off-by)' "$commit")
  matched=0
  malformed=0
  while IFS= read -r signoff; do
    [[ -n "$signoff" ]] || continue
    if [[ "$signoff" =~ $trailer ]]; then
      [[ "${BASH_REMATCH[1]}" != "$author" ]] || matched=1
    else
      malformed=1
    fi
  done <<< "$signoffs"

  if (( ! matched || malformed )); then
    echo "Commit $commit needs well-formed Signed-off-by trailers, including one matching the author email." >&2
    failed=1
  fi
done
exit "$failed"
