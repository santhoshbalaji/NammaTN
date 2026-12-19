/**
 * On-demand loader for the Google Identity Services script.
 *
 * The script used to be a <script> tag in index.html, which sent every
 * visitor's IP to Google on every page view. Only the login page needs it,
 * so it is injected here the first time sign-in UI actually renders —
 * anonymous browsing stays free of third-party requests.
 */
let gsiPromise: Promise<void> | null = null;

export function loadGoogleIdentity(): Promise<void> {
  if (gsiPromise) return gsiPromise;
  gsiPromise = new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = 'https://accounts.google.com/gsi/client';
    script.async = true;
    script.onload = () => resolve();
    script.onerror = () => {
      // Allow a retry on the next call (e.g. after connectivity returns).
      gsiPromise = null;
      reject(new Error('Failed to load Google Sign-In'));
    };
    document.head.appendChild(script);
  });
  return gsiPromise;
}
