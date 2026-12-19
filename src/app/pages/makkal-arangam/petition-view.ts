import type { BadgeVariants } from '@spartan-ng/helm/badge';
import type { I18nService } from '../../core/i18n/i18n.service';
import type { Petition, PetitionGoal } from '../../core/petitions/petition.service';

/** How a petition is put into words, shared by the list and the petition page. */

export interface StatusPill {
  /** English i18n key. */
  label: string;
  variant: BadgeVariants['variant'];
}

const PILLS: Record<string, StatusPill> = {
  gathering: { label: 'Collecting signatures', variant: 'brand' },
  // The wire value predates the wording: it means a NammaTN community goal was
  // reached. Nothing is requested from the Government.
  response_requested: { label: 'Community goal reached', variant: 'pending' },
  replied: { label: 'Reply recorded', variant: 'resolved' },
  accepted: { label: 'Accepted', variant: 'resolved' },
  implemented: { label: 'Implemented', variant: 'resolved' },
  declined: { label: 'Declined', variant: 'secondary' },
  hidden: { label: 'Not public', variant: 'secondary' },
  merged: { label: 'Merged', variant: 'secondary' },
};

/** The one status pill, derived by the server. */
export function statusPill(displayStatus: string): StatusPill {
  return PILLS[displayStatus] ?? PILLS['gathering'];
}

/** Signing is open in these states only; the server answers 409 otherwise. */
export function signingOpen(displayStatus: string): boolean {
  return ['gathering', 'response_requested', 'replied', 'accepted'].includes(displayStatus);
}

/**
 * The next NammaTN community goal and what it still needs — the API's `goal`,
 * worked out from the count so that a signature moves it at once. Null after
 * the last goal and when signing is closed.
 */
export function communityGoal(p: Pick<Petition, 'signatureCount' | 'nextMilestone'>): PetitionGoal | null {
  const target = p.nextMilestone;
  return target ? { target, remaining: Math.max(0, target - p.signatureCount) } : null;
}

/**
 * The place on a petition's card: its district, "3 districts" for one across
 * several, or "Statewide"; '' when it has no place.
 */
export function placeLabel(p: Petition, i18n: I18nService): string {
  if (p.districts?.length) return districtCountLabel(p.districts.length, i18n);
  if (p.statewide) return i18n.t('Statewide');
  return i18n.pick(p.districtName ?? '', p.districtNameLocal);
}

/** "3 districts", for a petition across several districts. */
export function districtCountLabel(count: number, i18n: I18nService): string {
  return i18n.tf('{count} districts', { count });
}

/**
 * The place in full, as the petition page shows it: the district names of one
 * across several, else "Statewide", else the area and district.
 */
export function placeInFull(p: Petition, i18n: I18nService): string {
  if (p.districts?.length) return p.districts.map((d) => i18n.pick(d.name, d.nameLocal)).join(', ');
  const place = placeLabel(p, i18n);
  return p.statewide ? place : [p.area, place].filter(Boolean).join(', ');
}

/** "Kavitha · Villupuram" — all the public is told about an author. */
export function authorLabel(p: Petition, i18n: I18nService): string {
  const name = p.authorFirstName === 'Citizen' || !p.authorFirstName ? i18n.t('Citizen') : p.authorFirstName;
  return [name, i18n.pick(p.authorDistrict ?? '', p.authorDistrictLocal)].filter(Boolean).join(' · ');
}

export function dateLabel(iso: string | null | undefined, i18n: I18nService): string {
  const d = iso ? new Date(iso) : null;
  if (!d || Number.isNaN(d.getTime())) return '';
  return d.toLocaleDateString(i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
}

/**
 * When one more post or signature fits, from a 429 `petition_quota` answer
 * (its `retryAfterSeconds`, or the Retry-After header), or null for any other
 * error — a per-network 429 says nothing about this account.
 */
export function quotaRetryAt(err: unknown, now = Date.now()): Date | null {
  const e = err as {
    status?: number;
    error?: { code?: string; retryAfterSeconds?: number } | null;
    headers?: { get?(name: string): string | null };
  } | null;
  if (e?.status !== 429 || e.error?.code !== 'petition_quota') return null;
  const secs = Number(e.error.retryAfterSeconds ?? e.headers?.get?.('Retry-After'));
  return Number.isFinite(secs) && secs > 0 ? new Date(now + secs * 1000) : null;
}

/** "3:40 pm" today, else "Sun, 20 Dec, 3:40 pm" — in the page's language. */
export function retryTimeLabel(at: Date, i18n: I18nService, now = new Date()): string {
  const sameDay = at.toDateString() === now.toDateString();
  return at.toLocaleString(i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', {
    ...(sameDay ? {} : { weekday: 'short', day: 'numeric', month: 'short' }),
    hour: 'numeric', minute: '2-digit',
  });
}

/** The account-quota messages, with a {time} from retryTimeLabel. */
export const QUOTA_CREATE = 'You have started as many petitions as you can for now. You can post again after {time}. Your draft is kept.';
export const QUOTA_SIGN = 'You have signed many petitions in a short time. You can sign again after {time}.';

export const INDEPENDENCE_NOTICE =
  'NammaTN is independent of the Government. A petition here is public, but it is not an official complaint, and a reply is not guaranteed.';

/** The permanent label on the list, petition and start pages (and the server's SSI body). */
export const INDEPENDENCE_LABEL = 'Independent — not the Government’s Makkal Arangam portal.';

/**
 * G.O.(Ms) No.31, AI, IT and Digital Services (C1) Department, 24.11.2026: the
 * Government's own Makkal Arangam portal. Its numbers are shown as a reference
 * only; NammaTN files nothing with the Government.
 */
export const GO_31 = {
  label: 'G.O.(Ms) No.31, 24.11.2026',
  href: 'https://cms.tn.gov.in/cms_migrated/document/GO/it_e_31_2026_Ms.pdf',
} as const;

/** The G.O.'s signature counts, with what it says happens at each on the Government's portal. */
export const OFFICIAL_MARKS: readonly { signatures: number; label: string }[] = [
  { signatures: 10000, label: 'Taken up for Government consideration' },
  { signatures: 500000, label: 'A one-day Assembly discussion' },
];

export const OFFICIAL_MARKS_NOTE =
  '10,000 / 5,00,000 — the numbers in G.O.(Ms) No.31 (24.11.2026) for the Government’s own Makkal Arangam portal. Signing on NammaTN files nothing with the Government and guarantees no reply.';
