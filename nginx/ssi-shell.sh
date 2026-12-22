#!/bin/sh
# Adds the nginx SSI markers to the client-render app shell (index.csr.html).
# Run at image build (Dockerfile.frontend), after the Angular build — the
# prerendered pages are left untouched, so they never carry SSI markers or a
# second title/description.
#
#   <html lang="en">            → lang="ta" for ?lang=ta (Tamil URLs use the shell).
#                                 Tested on $request_uri: try_files' fallback
#                                 redirect drops the args, so $arg_lang is empty.
#   <title> + description meta  → a stub block holding today's defaults, then an
#                                 include of the backend's per-URL head fragment
#                                 (/__seo/head, see nginx.conf). An empty, failed
#                                 or slow fragment falls back to the stub.
#   <app-root></app-root>       → an include of the server-written body
#                                 (/__seo/body; only petition, issue, place
#                                 and trip pages have one), which Angular replaces when it starts.
#                                 Falls back to empty, as today.
#
# Fails the build if the shell doesn't look as expected (so a change to
# src/index.html can't silently drop the per-URL meta) or if it was already
# processed.
set -eu
f="${1:?usage: ssi-shell.sh path/to/index.csr.html}"

count() { grep -c -- "$1" "$f" || true; }

[ "$(count '<!--#')" = 0 ] || { echo "ssi-shell: $f already has SSI markers" >&2; exit 1; }
[ "$(count '<html lang="en">')" = 1 ] || { echo "ssi-shell: expected one <html lang=\"en\"> in $f" >&2; exit 1; }
[ "$(count '<title>NammaTN</title>')" = 1 ] || { echo "ssi-shell: expected one <title>NammaTN</title> line in $f" >&2; exit 1; }
[ "$(count '<meta name="description"')" = 1 ] || { echo "ssi-shell: expected one description meta in $f" >&2; exit 1; }
[ "$(count '<app-root></app-root>')" = 1 ] || { echo "ssi-shell: expected one empty <app-root></app-root> in $f" >&2; exit 1; }

desc="$(grep -o '<meta name="description"[^>]*>' "$f")"
case "$desc" in *'|'*|*'&'*|*'\'*) echo "ssi-shell: description contains a sed metacharacter" >&2; exit 1 ;; esac

sed \
  -e '/<meta name="description"/d' \
  -e 's|<html lang="en">|<html lang="<!--# if expr="$request_uri = /[?\&]lang=ta(?![^\&])/" -->ta<!--# else -->en<!--# endif -->">|' \
  -e "s|<title>NammaTN</title>|<!--# block name=\"seo_default\" --><title>NammaTN</title>${desc}<!--# endblock --><!--# include virtual=\"/__seo/head?\$request_uri\" stub=\"seo_default\" -->|" \
  -e 's|<app-root></app-root>|<!--# block name="seo_empty" --><!--# endblock --><app-root><!--# include virtual="/__seo/body?$request_uri" stub="seo_empty" --></app-root>|' \
  "$f" > "$f.ssi-tmp"
mv "$f.ssi-tmp" "$f"

[ "$(count 'include virtual="/__seo/head?$request_uri" stub="seo_default"')" = 1 ] || { echo "ssi-shell: include not inserted" >&2; exit 1; }
[ "$(count '<meta name="description"')" = 1 ] || { echo "ssi-shell: description not moved into the stub" >&2; exit 1; }
[ "$(count 'include virtual="/__seo/body?$request_uri" stub="seo_empty"')" = 1 ] || { echo "ssi-shell: body include not inserted" >&2; exit 1; }
echo "ssi-shell: per-URL head and body includes added to $f"
