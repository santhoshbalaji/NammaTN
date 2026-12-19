/**
 * Words for official links under a petition (`petition_links`), shared by the
 * public information page and Admin → Petitions. English keys; the Tamil is in
 * `PETITIONS_TA` (petitions.i18n.ts).
 */

/** What a link points to (`kind` / `targetType`). */
export const LINK_KINDS: readonly { value: string; label: string }[] = [
  { value: 'hospital', label: 'Health facility' },
  { value: 'police_station', label: 'Police station' },
  { value: 'local_body', label: 'Local body' },
  { value: 'scheme', label: 'Government scheme' },
  { value: 'commitment', label: 'Government commitment' },
  { value: 'policy_table', label: 'Policy Note table' },
  { value: 'source', label: 'Official page' },
];

/** How the record bears on the petition. */
export const LINK_RELATIONS: readonly { value: string; label: string }[] = [
  { value: 'serves_area', label: 'Serves this area' },
  { value: 'related_programme', label: 'Related programme' },
  { value: 'official_statement', label: 'Official statement' },
];

/** A scheme's or commitment's recorded status, or a local body's kind. */
const LINK_STATUS: Readonly<Record<string, string>> = {
  promised: 'Promised',
  in_progress: 'In progress',
  achieved: 'Achieved',
  stalled: 'Stalled',
  dropped: 'Dropped',
  'on-going': 'Ongoing',
  corporation: 'Municipal corporation',
  municipality: 'Municipality',
  town_panchayat: 'Town panchayat',
  panchayat_union: 'Panchayat union',
  village_panchayat: 'Village panchayat',
};

export function linkKindLabel(kind: string): string {
  return LINK_KINDS.find((k) => k.value === kind)?.label ?? kind;
}

export function linkRelationLabel(relation: string): string {
  return LINK_RELATIONS.find((r) => r.value === relation)?.label ?? relation;
}

/** The English key for a status, or the status as recorded when unknown. */
export function linkStatusLabel(status: string): string {
  return LINK_STATUS[status] ?? status;
}

/** Every English key above, for the Tamil-coverage tests. */
export const LINK_LABEL_KEYS: readonly string[] = [
  ...LINK_KINDS.map((k) => k.label), ...LINK_RELATIONS.map((r) => r.label), ...Object.values(LINK_STATUS),
];

/**
 * The server's rule for a link's source: https, a host under .gov.in or
 * .nic.in (which covers .tn.gov.in), no user info.
 */
export function officialSourceUrl(raw: string): boolean {
  if (!raw.startsWith('https://') || raw.length > 1000) return false;
  try {
    const u = new URL(raw);
    const host = u.hostname.toLowerCase();
    return u.protocol === 'https:' && !u.username && !u.password && /^[a-z0-9.-]+$/.test(host) && !host.includes('..')
      && (host.endsWith('.gov.in') || host.endsWith('.nic.in'));
  } catch {
    return false;
  }
}

/** The server's money test for a title, page or note (₹, Rs, crore, lakh, rupees, கோடி, லட்சம், ரூ., ரூபா). */
export function mentionsMoney(s: string): boolean {
  return /₹|Rs\.?|crore|கோடி|ரூ(?:[^\u0B80-\u0BFF]|$)|ரூபா/u.test(s)
    || /₹|\brs\.?\s*[0-9]|\binr\b|\bcrores?\b|\blakhs?\b|\brupees?\b|கோடி|லட்சம்|ரூபா|ரூ\./iu.test(s);
}
