import { calendarDates, daysAway, fullMoonTimes, nextMoon, routeUrl, whatsappUrl } from './visit-format';

describe('visit formats', () => {
  it('shows a calendar date as written, in any time zone', () => {
    expect(calendarDates({ from: '2027-01-22', to: '2027-01-22' }, 'en')).toMatch(/^Fri, 22 Jan,? 2027$/);
    expect(calendarDates({ from: '2027-01-15', to: '2027-01-17' }, 'en')).toMatch(/^Fri, 15 Jan,? 2027 – Sun, 17 Jan,? 2027$/);
  });

  it('shows full moon times in Indian time as sent', () => {
    expect(fullMoonTimes({ start: '2027-01-21T21:30', end: '2027-01-22T17:47' }, 'en').replace(/\u202f/g, ' '))
      .toBe('Thu, 21 Jan, 9:30 pm – Fri, 22 Jan, 5:47 pm');
  });

  it('says when the next full moon is in the words of the server page', () => {
    const moon = { start: '2027-01-21T21:30', end: '2027-01-22T17:47' };
    const fill = (s: string, p: Record<string, unknown>) => s.replace(/\{(\w+)\}/g, (_, k: string) => String(p[k]));
    const en = { lang: () => 'en', tf: fill } as unknown as Parameters<typeof nextMoon>[1];
    const ta = { lang: () => 'ta', tf: (_: string, p: Record<string, unknown>) => fill('{from} முதல் {to} வரை.', p) } as unknown as Parameters<typeof nextMoon>[1];
    expect(nextMoon(moon, en, new Date('2027-01-01T04:30:00Z'))).toBe('Next full moon: 21 January 2027, 9:30 pm to 22 January 2027, 5:47 pm.');
    expect(nextMoon(moon, en, new Date('2027-01-21T16:00:00Z'))).toMatch(/^Full moon now: /);
    expect(nextMoon(moon, ta, new Date('2027-01-01T04:30:00Z'))).toBe('21 ஜனவரி 2027, இரவு 9:30 முதல் 22 ஜனவரி 2027, மாலை 5:47 வரை.');
  });

  it('keeps the reader’s language in a shared link and skips empty lines', () => {
    const url = decodeURIComponent(whatsappUrl(['பழநி', ''], '/heritage/palani-murugan-temple', 'ta'));
    expect(url).toBe('https://wa.me/?text=பழநி\nhttps://nammatn.in/heritage/palani-murugan-temple?lang=ta');
  });

  it('adds the language to a link that already has a question', () => {
    expect(decodeURIComponent(whatsappUrl([], '/visit/plan?p=a,b', 'ta'))).toContain('/visit/plan?p=a,b&lang=ta');
  });

  it('counts days by the date in India', () => {
    const late = new Date('2026-12-22T19:00:00Z'); // 00:30 on the 23rd in India
    expect(daysAway('2026-12-23T10:47', late)).toBe(0);
    expect(daysAway('2027-01-15', late)).toBe(23);
  });

  it('routes through every stop to the last one', () => {
    const url = new URL(routeUrl([{ lat: 1, lng: 2 }, { lat: 3, lng: 4 }, { lat: 5, lng: 6 }]));
    expect(url.searchParams.get('waypoints')).toBe('1,2|3,4');
    expect(url.searchParams.get('destination')).toBe('5,6');
  });
});
