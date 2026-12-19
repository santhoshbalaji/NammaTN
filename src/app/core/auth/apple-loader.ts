/**
 * On-demand loader for Apple's "Sign in with Apple" JS SDK.
 *
 * Mirrors gsi-loader.ts: the script is injected the first time the login UI
 * renders rather than from index.html, so anonymous browsing stays free of the
 * third-party request.
 */
let applePromise: Promise<void> | null = null;

export function loadAppleId(): Promise<void> {
  if (applePromise) return applePromise;
  applePromise = new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src =
      'https://appleid.cdn-apple.com/appleauth/static/jsapi/appleid/1/en_US/appleid.auth.js';
    script.async = true;
    script.onload = () => resolve();
    script.onerror = () => {
      // Allow a retry on the next call (e.g. after connectivity returns).
      applePromise = null;
      reject(new Error('Failed to load Apple Sign-In'));
    };
    document.head.appendChild(script);
  });
  return applePromise;
}
