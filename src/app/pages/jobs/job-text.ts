import type { JobPost, JobRow, JobSource } from '../../core/jobs/jobs.models';
import type { I18nService } from '../../core/i18n/i18n.service';
import { dayText, daysAway, localText } from '../../shared/area/dam-text';
import { displayCase } from '../../ui/display-text';

type I18n = Pick<I18nService, 't' | 'tf' | 'lang' | 'pick'>;

const SHOWN_POSTS = 3;
/** A source not read for this long is named on the page. */
const STALE_MS = 24 * 3_600_000;

const officialTitle = (j: JobRow, i18n: I18n) => i18n.pick(displayCase(j.title), j.titleLocal);

/** What a job is called: its posts, else the notice's title. Mirrors jobName in seo_jobs.go. */
export function jobName(j: JobRow, i18n: I18n): string {
  if (!j.posts.length) return officialTitle(j, i18n);
  const names = j.posts.slice(0, SHOWN_POSTS).map((p) => localText(p, i18n)).join(', ');
  const more = j.posts.length - SHOWN_POSTS;
  return more > 0 ? i18n.tf('{names} and {n} more', { names, n: more }) : names;
}

/** The notice's own title, under the posts. */
export const jobSubtitle = (j: JobRow, i18n: I18n) => (j.posts.length ? officialTitle(j, i18n) : '');

export function clockText(time: string, i18n: I18n): string {
  const [h, m] = time.split(':').map(Number);
  return new Intl.DateTimeFormat(i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { hour: 'numeric', minute: '2-digit', hour12: true, timeZone: 'UTC' }).format(Date.UTC(2000, 0, 1, h, m));
}

/** "Wednesday, 30 December, 5:45 pm". */
export function lastDateText(j: JobRow, i18n: I18n): string {
  if (!j.lastDate) return i18n.t('See the notice');
  const day = dayText(j.lastDate, i18n);
  return j.lastTime ? `${day}, ${clockText(j.lastTime, i18n)}` : day;
}

export function daysLeft(today: string, j: JobRow): number | null {
  return j.lastDate ? Math.round((Date.parse(j.lastDate) - Date.parse(today)) / 86_400_000) : null;
}

/** "Last day today", "Ends tomorrow", "7 days left"; '' without a last date. */
export function leftText(today: string, j: JobRow, i18n: I18n): string {
  const n = daysLeft(today, j);
  if (n === null) return '';
  return n <= 0 ? i18n.t('Last day today') : n === 1 ? i18n.t('Ends tomorrow') : i18n.tf('{n} days left', { n });
}

/** Where the job is: a district or the whole State. */
export function placeText(j: JobRow, i18n: I18n): string {
  return j.district ? localText(j.district, i18n) : i18n.t('All of Tamil Nadu');
}

/** "Notice planned for 5 April 2027" / "Exam on 10 January 2027 · In 18 days". */
export function aheadText(today: string, j: JobRow, i18n: I18n): string {
  if (j.planned) return i18n.tf('Notice planned for {day}', { day: dayText(j.posted ?? '', i18n, true) });
  return `${i18n.tf('Exam on {day}', { day: dayText(j.exam ?? '', i18n, true) })} · ${daysAway(today, j.exam ?? today, i18n)}`;
}

export function matches(j: JobRow, q: string): boolean {
  if (!q) return true;
  const text = [j.title, j.titleLocal, j.number, j.office.en, j.office.ta, j.district?.en, j.district?.ta, ...j.posts.flatMap((p) => [p.en, p.ta]),
    ...(j.read?.posts ?? []).flatMap((p) => (p.routes ?? []).flatMap((r) => [r.text.en, r.text.ta]))].join(' ').toLowerCase();
  return q.split(/\s+/).every((w) => text.includes(w));
}

/** Sources that could not be read for a day or more. `now` is in milliseconds. */
export function staleSources(sources: readonly JobSource[], now: number): JobSource[] {
  return sources.filter((s) => !s.readAt || now - Date.parse(s.readAt) > STALE_MS);
}

/** "24 posts"; '' when the notice gives no number. */
export function vacancyText(p: JobPost, i18n: I18n): string {
  return !p.vacancies ? '' : p.vacancies === 1 ? i18n.t('1 post') : i18n.tf('{n} posts', { n: p.vacancies.toLocaleString('en-IN') });
}

const PER = { month: '{pay} a month', day: '{pay} a day', case: '{pay} a case' } as const;

/** "₹15,000 a month", "₹35,400 to ₹1,30,400 a month". */
export function payText(p: JobPost, i18n: I18n): string {
  if (!p.pay) return '';
  const rs = (n: number) => `₹${n.toLocaleString('en-IN')}`;
  const pay = p.pay.max ? i18n.tf('{low} to {high}', { low: rs(p.pay.min), high: rs(p.pay.max) }) : rs(p.pay.min);
  return i18n.tf(PER[p.pay.per], { pay });
}

const WAYS: Readonly<Record<string, string>> = { online: 'Online', email: 'By email', post: 'By post', 'in-person': 'In person', interview: 'Walk-in interview' };

/** "How to apply: by post, in person". */
export function applyText(j: JobRow, i18n: I18n): string {
  const ways = (j.read?.apply ?? []).flatMap((w) => (WAYS[w] ? [i18n.t(WAYS[w])] : []));
  return ways.length ? i18n.tf('How to apply: {ways}', { ways: ways.join(', ') }) : '';
}
