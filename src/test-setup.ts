import { beforeEach } from 'vitest';

// The unit-test runner reuses one jsdom across spec files. I18nService persists
// the chosen language to localStorage, so a spec that switches to Tamil would
// leak into every later spec. Start each test in the default (English).
beforeEach(() => {
  try { localStorage.removeItem('nammatn-lang'); } catch { /* no storage */ }
});
