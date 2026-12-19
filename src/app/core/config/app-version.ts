/**
 * The web client version sent to the backend on every API request
 * (`X-Client-Version`) so it can apply the version policy / feature flags from
 * `GET /app-config`. The web app is evergreen, so this is informational — the
 * server never forces a web upgrade — but it lets the same versioning machinery
 * the native apps use observe the web build too.
 *
 * Kept as a hand-maintained constant rather than importing package.json (which
 * is `0.0.0` and not resolvable from the app tsconfig). Bump on meaningful
 * releases; the value is opaque to the client.
 */
export const APP_VERSION = '1.0.0';

/** Client type header value — the backend branches its version policy on this. */
export const CLIENT_TYPE = 'web';
