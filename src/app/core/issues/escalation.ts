/**
 * Official escalation contacts per issue category — the government helpline a
 * citizen can call alongside (not instead of) their NammaTN report. Shared by
 * the issue-detail sidebar and the post-submit success panel.
 */
export interface EscalationInfo {
  title: string;
  phone?: string;
  phones?: string[];
  note?: string;
}

export const ESCALATION: Record<string, EscalationInfo> = {
  'corruption-bribery': {
    title: 'Directorate of Vigilance & Anti-Corruption (DVAC)',
    phones: ['1064', '1965', '044-2231 0989'],
    note: 'Call 1064 (anti-corruption helpline) or file a formal complaint with DVAC for investigation. 1965 is the vigilance helpline.',
  },
  'women-safety': {
    title: 'Women & Child Safety Helplines',
    phones: ['112', '181', '1091', '1098', '100'],
    note: 'In immediate danger, call 112 now. 181 / 1091 — 24×7 Women Helpline. 1098 — Childline. This app tracks issues; it does not dispatch emergency help.',
  },
  'crime-reporting': {
    title: 'Police & Crime Helplines',
    phones: ['112', '100', '1930', '1091'],
    note: 'Call 112 for a crime in progress. 1930 — cyber & online-financial fraud (report within the golden hour at cybercrime.gov.in). This app records your report; it is not an FIR — visit/contact the jurisdictional station to register one.',
  },
  'electricity': { title: 'TANGEDCO Consumer Helpline', phone: '1912', note: 'For power outages, billing disputes, and electrical hazards.' },
  'water-supply': { title: 'TWAD / CMWSSB Helpline', phone: '1916', note: 'For water supply, contamination, and pipeline issues.' },
  'public-health': { title: 'TN Health Helpline', phone: '104', note: 'Medical helpline — also for food safety complaints.' },
  'public-transport': { title: 'MTC / TNSTC Complaint', phone: '1800-425-1616', note: 'For bus service, overcharging, and safety issues.' },
  'roads-potholes': { title: 'Highways Helpline', phone: '1800-425-1664', note: 'For road damage, potholes, and highway safety.' },
  'ration-pds': { title: 'Civil Supplies Helpline', phone: '1967', note: 'For ration card issues, denial of supplies, and quality complaints.' },
  'police': { title: 'TN Police Emergency', phone: '100', note: 'Emergency line. For non-urgent complaints, visit the nearest police station.' },
};

/** Escalation entry for a category, or null when none is curated. */
export function escalationFor(categorySlug?: string): EscalationInfo | null {
  if (!categorySlug) return null;
  return ESCALATION[categorySlug] ?? null;
}

/** The single most-dialable number of an escalation entry. */
export function escalationPhone(esc: EscalationInfo): string | undefined {
  return esc.phone ?? esc.phones?.[0];
}
