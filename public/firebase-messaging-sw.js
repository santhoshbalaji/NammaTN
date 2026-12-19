/* Firebase Cloud Messaging background service worker.
 *
 * Shows push notifications when the web app is closed or backgrounded and routes
 * a click to the linked issue. WebPushService registers this at a dedicated
 * scope (/firebase-cloud-messaging-push-scope) so it coexists with the Angular
 * PWA worker (ngsw-worker.js at '/'). The Firebase config is passed via the
 * ?config= query param at registration time, so this static file carries no keys
 * and needs no build step.
 */
/* global importScripts, firebase, clients */
importScripts('https://www.gstatic.com/firebasejs/10.14.1/firebase-app-compat.js');
importScripts('https://www.gstatic.com/firebasejs/10.14.1/firebase-messaging-compat.js');

let config = {};
try {
  config = JSON.parse(decodeURIComponent(new URL(self.location).searchParams.get('config') || '{}'));
} catch (_e) {
  config = {};
}

if (config && config.apiKey) {
  firebase.initializeApp(config);
  // Initialising messaging is enough: the SDK auto-displays the `webpush`
  // notification the backend sends while backgrounded. Click routing is below.
  firebase.messaging();
}

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  const data = event.notification.data || {};
  // FCM nests the original data under FCM_MSG for auto-displayed notifications.
  const issueId =
    data.issueId || (data.FCM_MSG && data.FCM_MSG.data && data.FCM_MSG.data.issueId);
  const path = issueId ? `/issues/${issueId}` : '/notifications';
  event.waitUntil(
    (async () => {
      const wins = await clients.matchAll({ type: 'window', includeUncontrolled: true });
      for (const w of wins) {
        if (w.url.startsWith(self.location.origin)) {
          await w.focus();
          if ('navigate' in w) await w.navigate(path);
          return;
        }
      }
      await clients.openWindow(path);
    })(),
  );
});
