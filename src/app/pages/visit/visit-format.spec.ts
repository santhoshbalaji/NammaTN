import { calendarDates, fullMoonTimes, whatsappUrl } from './visit-format';

describe('visit formats', () => {
  it('shows a calendar date as written, in any time zone', () => {
    expect(calendarDates({ from: '2027-01-22', to: '2027-01-22' }, 'en')).toMatch(/^Fri, 22 Jan,? 2027$/);
    expect(calendarDates({ from: '2027-01-15', to: '2027-01-17' }, 'en')).toMatch(/^Fri, 15 Jan,? 2027 – Sun, 17 Jan,? 2027$/);
  });

  it('shows full moon times in Indian time as sent', () => {
    expect(fullMoonTimes({ start: '2027-01-21T21:30', end: '2027-01-22T17:47' }, 'en').replace(/\u202f/g, ' '))
      .toBe('Thu, 21 Jan, 9:30 pm – Fri, 22 Jan, 5:47 pm');
  });

  it('keeps the reader’s language in a shared link and skips empty lines', () => {
    const url = decodeURIComponent(whatsappUrl(['பழநி', ''], '/heritage/palani-murugan-temple', 'ta'));
    expect(url).toBe('https://wa.me/?text=பழநி\nhttps://nammatn.in/heritage/palani-murugan-temple?lang=ta');
  });
});
