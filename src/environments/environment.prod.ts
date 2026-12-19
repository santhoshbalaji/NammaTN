export const environment = {
  production: true,
  apiUrl: '/api/v1',
  googleClientId: '875300393873-qgmb17nhrb5rr5e6vvi7jem67vkm764g.apps.googleusercontent.com', // Set your Google OAuth Client ID here for local dev
  // "Sign in with Apple" on web — set to your Apple Services ID (e.g. in.nammatn.web)
  // once created; the Apple button only renders when this is set.
  appleServicesId: '',
  appleRedirectUri: '',
  // Firebase Web Push (FCM). Project-level fields are pre-filled from the Android
  // google-services.json (same Firebase project). Add a *Web* app in the Firebase
  // console to get the web `apiKey` + `appId`, and generate a VAPID key under
  // Cloud Messaging → Web Push certificates. Web push stays inert until both the
  // apiKey and the VAPID key are set.
  firebase: {
    apiKey: 'AIzaSyDfedy2TqhPiNklw0waSjMxaaZlDhKVc-k',
    authDomain: 'rfa-dashboard-413905.firebaseapp.com',
    projectId: 'rfa-dashboard-413905',
    storageBucket: 'rfa-dashboard-413905.firebasestorage.app',
    messagingSenderId: '875300393873',
    appId: '1:875300393873:web:72e68ac12ce7121e2d0030',
    measurementId: 'G-B29PKRM2D2'
  },
  firebaseVapidKey:
    'BDpNdWC1phx9kK1ASOzZBk-C3zCgHfD2GSxd5MPXdr81ha2vM976wLzlMpd_qNHkndU8NcJLTevdfHQypRlogzA'
};
