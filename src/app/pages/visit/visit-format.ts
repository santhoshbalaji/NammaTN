import type { I18nService, Lang } from '../../core/i18n/i18n.service';
import type { CalendarDay, FullMoon } from '../../core/heritage/heritage.models';

/** Formats a calendar date or an Indian wall-clock time as written: no time-zone shift on any device. */
function format(value: string, lang: Lang, options: Intl.DateTimeFormatOptions): string {
  const d = new Date(value.length > 10 ? `${value}:00Z` : `${value}T00:00:00Z`);
  return new Intl.DateTimeFormat(lang === 'ta' ? 'ta-IN' : 'en-IN', { ...options, timeZone: 'UTC' }).format(d);
}

const DAY: Intl.DateTimeFormatOptions = { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' };
const MOMENT: Intl.DateTimeFormatOptions = { weekday: 'short', day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit', hour12: true };

export function calendarDates(d: Pick<CalendarDay, 'from' | 'to'>, lang: Lang): string {
  return d.from === d.to ? format(d.from, lang, DAY) : `${format(d.from, lang, DAY)} – ${format(d.to, lang, DAY)}`;
}

export function fullMoonTimes(m: FullMoon, lang: Lang): string {
  return `${format(m.start, lang, MOMENT)} – ${format(m.end, lang, MOMENT)}`;
}

/** "21 January 2027, 9:30 pm"; Tamil names the part of the day. Mirrors seoMoment in seo_visit.go. */
function moment(value: string, lang: Lang): string {
  const h = Number(value.slice(11, 13));
  const clock = `${h % 12 || 12}:${value.slice(14, 16)}`;
  const part = h >= 3 && h < 6 ? 'அதிகாலை' : h >= 6 && h < 12 ? 'காலை' : h >= 12 && h < 16 ? 'பிற்பகல்' : h >= 16 && h < 19 ? 'மாலை' : 'இரவு';
  const day = [{ day: 'numeric' }, { month: 'long' }, { year: 'numeric' }].map((o) => format(value, lang, o as Intl.DateTimeFormatOptions)).join(' ');
  return `${day}, ${lang === 'ta' ? `${part} ${clock}` : `${clock} ${h < 12 ? 'am' : 'pm'}`}`;
}

/** When the coming full moon is, or the one on now. Mirrors seoNextMoon in seo_visit.go. */
export function nextMoon(m: FullMoon, i18n: Pick<I18nService, 'lang' | 'tf'>, now = new Date()): string {
  const ist = new Date(now.getTime() + 330 * 60000).toISOString().slice(0, 16);
  const when = { from: moment(m.start, i18n.lang()), to: moment(m.end, i18n.lang()) };
  return m.start <= ist ? i18n.tf('Full moon now: {from} to {to}.', when) : i18n.tf('Next full moon: {from} to {to}.', when);
}

/** Day and short month for a calendar tile. */
export function dayTile(date: string, lang: Lang): { day: string; month: string } {
  return { day: String(Number(date.slice(8, 10))), month: format(date.slice(0, 10), lang, { month: 'short' }) };
}

/** Days from today in India until a date; negative once it has begun. */
export function daysAway(date: string, now = new Date()): number {
  const today = new Date(now.getTime() + 330 * 60000).toISOString().slice(0, 10);
  return Math.round((Date.parse(date.slice(0, 10)) - Date.parse(today)) / 86400000);
}

/** When a fare was read, in the reader's words: "22 Dec, 9:05 pm". */
export function readAt(iso: string, lang: Lang): string {
  return new Intl.DateTimeFormat(lang === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit', timeZone: 'Asia/Kolkata' }).format(new Date(iso));
}

/** Google Maps route through all stops, from where the reader is; the last stop is the destination. */
export function routeUrl(stops: readonly { lat: number; lng: number }[]): string {
  const at = stops.slice(0, 10).map((s) => `${s.lat},${s.lng}`);
  const last = at.pop();
  return `https://www.google.com/maps/dir/?api=1&destination=${last}${at.length ? `&waypoints=${encodeURIComponent(at.join('|'))}` : ''}`;
}

/** Google Maps route from where the reader is. */
export function directionsUrl(lat: number, lng: number): string {
  return `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}`;
}

/** Opens WhatsApp with the text ready to send; the reader picks the chat. */
export function whatsappUrl(lines: string[], path: string, lang: Lang): string {
  const url = `https://nammatn.in${path}${lang === 'ta' ? (path.includes('?') ? '&' : '?') + 'lang=ta' : ''}`;
  return `https://wa.me/?text=${encodeURIComponent([...lines.filter(Boolean), url].join('\n'))}`;
}

/** A straight-line distance needs no decimals once it is long. */
export function shownKm(km: number): number {
  return km < 10 ? km : Math.round(km);
}
