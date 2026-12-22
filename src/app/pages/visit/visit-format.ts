import type { Lang } from '../../core/i18n/i18n.service';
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

/** Google Maps route from where the reader is. */
export function directionsUrl(lat: number, lng: number): string {
  return `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}`;
}

/** Opens WhatsApp with the text ready to send; the reader picks the chat. */
export function whatsappUrl(lines: string[], path: string, lang: Lang): string {
  const url = `https://nammatn.in${path}${lang === 'ta' ? '?lang=ta' : ''}`;
  return `https://wa.me/?text=${encodeURIComponent([...lines.filter(Boolean), url].join('\n'))}`;
}

/** A straight-line distance needs no decimals once it is long. */
export function shownKm(km: number): number {
  return km < 10 ? km : Math.round(km);
}
