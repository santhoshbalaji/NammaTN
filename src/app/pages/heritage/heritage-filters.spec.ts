import { describe, expect, it } from 'vitest';
import type { HeritageSite } from '../../core/heritage/heritage.models';
import { HERITAGE_ERAS, eraMeta } from '../../core/heritage/heritage.models';
import { matchesHeritage } from './heritage-explorer.component';

const site = (p: Partial<HeritageSite>): HeritageSite => ({
  id: 1, slug: 's', name: 'Brihadisvara Temple', category: 'temple', era: 'chola', latitude: 10.78, longitude: 79.13,
  summary: '', protection: 'UNESCO', districtId: 25, district: 'Thanjavur', nameLocal: 'தஞ்சைப் பெருவுடையார் கோயில்', ...p,
});
const none = { era: '', category: '', protection: '', q: '', district: '' };

describe('heritage explorer filters', () => {
  it('matches every filter over the site fields', () => {
    const s = site({});
    expect(matchesHeritage(s, none)).toBe(true);
    expect(matchesHeritage(s, { ...none, era: 'chola', category: 'temple', protection: 'UNESCO', district: '25' })).toBe(true);
    expect(matchesHeritage(s, { ...none, era: 'pallava' })).toBe(false);
    expect(matchesHeritage(s, { ...none, protection: 'UNESCO' })).toBe(true);
    expect(matchesHeritage(site({ protection: 'ASI' }), { ...none, protection: 'UNESCO' })).toBe(false);
    expect(matchesHeritage(s, { ...none, district: '7' })).toBe(false);
  });

  it('search covers name, Tamil name, location and district (every word)', () => {
    const s = site({ location: 'Thanjavur town' });
    expect(matchesHeritage(s, { ...none, q: 'brihad thanjavur' })).toBe(true);
    expect(matchesHeritage(s, { ...none, q: 'பெருவுடையார்' })).toBe(true);
    expect(matchesHeritage(s, { ...none, q: 'madurai' })).toBe(false);
  });

  it('skip ignores the named filters (contextual chip counts)', () => {
    const s = site({});
    expect(matchesHeritage(s, { ...none, era: 'pallava', category: 'temple' }, ['era'])).toBe(true);
    expect(matchesHeritage(s, { ...none, era: 'pallava', category: 'fort' }, ['era'])).toBe(false);
  });

  it('era colours are token references, unknown eras fall back to the neutral token', () => {
    for (const e of HERITAGE_ERAS) {
      expect(e.color).toBe(`var(--heritage-era-${e.id})`);
      expect(e.token).toBe(`--heritage-era-${e.id}`);
    }
    expect(eraMeta('mystery').color).toBe('var(--heritage-era-unknown)');
    expect(eraMeta('mystery').label).toBe('mystery');
  });
});
