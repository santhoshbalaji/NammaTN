#!/bin/sh
set -eu

# The value is emitted into a quoted JavaScript string by envsubst. CARTO keys
# use URL-safe characters; reject anything else before nginx starts so malformed
# configuration cannot break or inject the runtime config document.
case "${CARTO_BASEMAP_API_KEY:-}" in
  ''|*[!A-Za-z0-9_-]*)
    echo 'CARTO_BASEMAP_API_KEY is missing or has an invalid format' >&2
    exit 1
    ;;
esac
