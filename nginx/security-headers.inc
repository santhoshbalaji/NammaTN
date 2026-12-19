# Security headers for everything nginx serves itself (the SPA + static assets).
#
# nginx `add_header` is NOT inherited into a location that declares its own
# add_header, so this file must be included in EVERY content-serving location
# (each one sets Cache-Control). The /api/ and health proxy locations are left
# out on purpose — the Go backend sets its own security headers and duplicating
# them here would emit conflicting doubles.
#
# CSP notes:
#  - script-src/frame-src allow accounts.google.com for Google Sign-In (loaded
#    on demand on the login page).
#  - style-src 'unsafe-inline' is required by Angular component styles and the
#    GSI button.
#  - img-src stays broad (https: http:): map tile providers (Carto/Esri/OSM)
#    and the object-store photo host vary by deployment; images cannot execute
#    script. http: additionally covers the local MinIO stack.
#  - connect-src https: covers the presigned direct-to-storage uploads (R2 in
#    production); localhost:9002 is the local MinIO equivalent.
#  - worker-src 'self' covers the ngsw service worker.
#  - static.cloudflareinsights.com is allowed in script-src/connect-src because
#    Cloudflare Web Analytics injects its beacon.min.js at the edge; without this
#    the browser blocks it and logs a CSP error on every page. (The beacon is an
#    external `src` script, so no 'unsafe-inline' is needed. If Cloudflare Rocket
#    Loader is enabled it rewrites scripts inline and WILL need disabling at the
#    edge instead — do not add 'unsafe-inline' here.)
add_header X-Content-Type-Options "nosniff" always;
add_header X-Frame-Options "DENY" always;
add_header Referrer-Policy "strict-origin-when-cross-origin" always;
add_header Permissions-Policy "geolocation=(self), camera=(), microphone=(), payment=(), usb=()" always;
add_header Cross-Origin-Opener-Policy "same-origin-allow-popups" always;
add_header Strict-Transport-Security "max-age=15552000" always;
add_header Content-Security-Policy "default-src 'self'; script-src 'self' https://accounts.google.com https://static.cloudflareinsights.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https: http:; font-src 'self' data:; connect-src 'self' https: http://localhost:9002; frame-src https://accounts.google.com; worker-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'" always;
