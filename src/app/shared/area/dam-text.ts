import type { DamRow, LocalText } from '../../core/areas/area.models';
import type { I18nService } from '../../core/i18n/i18n.service';

type I18n = Pick<I18nService, 't' | 'tf' | 'lang' | 'pick'>;

export function localText(t: LocalText, i18n: I18n): string {
  return i18n.pick(t.en, t.ta);
}

const num = (v: number, places: number) => new Intl.NumberFormat('en-IN', { maximumFractionDigits: places }).format(v);

export function feet(v: number, i18n: I18n): string {
  return i18n.tf('{n} ft', { n: num(v, 2) });
}

/** Million cubic feet, as the report counts. */
export function mcft(v: number, i18n: I18n): string {
  return i18n.tf('{n} million cubic ft', { n: num(v, v < 100 ? 1 : 0) });
}

/** "62.21 ft of 120 ft", or only the level when the full mark is not known. */
export function levelText(d: DamRow, i18n: I18n): string {
  const l = d.level;
  if (!l) return i18n.t('No reading this week');
  return l.fullFt ? i18n.tf('{level} ft of {full} ft', { level: num(l.levelFt, 2), full: num(l.fullFt, 2) }) : feet(l.levelFt, i18n);
}

/** "Down 0.08 ft since the last report"; '' when there is nothing to compare with. */
export function changeText(d: DamRow, i18n: I18n): string {
  const c = d.level?.changeFt;
  if (c === undefined) return '';
  if (Math.abs(c) < 0.005) return i18n.t('No change since the last report');
  return i18n.tf(c > 0 ? 'Up {n} ft since the last report' : 'Down {n} ft since the last report', { n: num(Math.abs(c), 2) });
}

/** A dam the report gives as fully empty: it can also mean no reading. */
export function readsZero(d: DamRow): boolean {
  return d.level?.levelFt === 0 && d.level.storageMcft === 0;
}

export function pctText(v: number): string {
  return `${v > 0 && v < 1 ? '<1' : Math.round(v)}%`;
}

/** The most water first; dams without a reading last. */
export function byStorage(a: DamRow, b: DamRow): number {
  return (b.level?.storageMcft ?? -1) - (a.level?.storageMcft ?? -1);
}

/** "Friday, 25 December". */
export function dayText(day: string, i18n: I18n, year = false): string {
  const at = Date.parse(`${day}T00:00:00Z`);
  if (Number.isNaN(at)) return '';
  return new Intl.DateTimeFormat(i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', {
    ...(year ? { year: 'numeric' } : { weekday: 'long' }), day: 'numeric', month: 'long', timeZone: 'UTC',
  }).format(at);
}

export function daysAway(today: string, day: string, i18n: I18n): string {
  const n = Math.round((Date.parse(day) - Date.parse(today)) / 86_400_000);
  return n <= 0 ? i18n.t('Today') : n === 1 ? i18n.t('Tomorrow') : i18n.tf('In {n} days', { n });
}
