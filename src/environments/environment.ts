export const environment = {
  production: false,
  apiUrl: '/api/v1',
  googleClientId: '875300393873-qgmb17nhrb5rr5e6vvi7jem67vkm764g.apps.googleusercontent.com', // Set your Google OAuth Client ID here for local dev
  // "Sign in with Apple" on web. Set appleServicesId to your Apple Services ID
  // (e.g. in.nammatn.web) once created in the Apple Developer portal; the Apple
  // button only renders when it is set. appleRedirectUri must be a return URL
  // registered on that Services ID (defaults to <origin>/login when blank).
  appleServicesId: '',
  appleRedirectUri: '',
  // Firebase Web Push (FCM) — see environment.prod.ts. Empty here so local dev
  // doesn't prompt for notifications; fill to test web push locally.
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
