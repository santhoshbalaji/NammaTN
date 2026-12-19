import { OfficialContactChannel, SocialAgency } from './social.service';

export interface ContactScope { departmentSlug: string; districtId: number; localBodyId: number; }

export const CONTACT_KINDS = [['phone', 'Phone'], ['whatsapp', 'WhatsApp'], ['email', 'Email'], ['portal', 'Web portal'], ['postal', 'Postal address']] as const;
export const CONTACT_PURPOSES = [['grievance', 'Complaints / grievances'], ['enquiry', 'General enquiries'], ['emergency', 'Emergencies'], ['information', 'Information only']] as const;

export function contactFresh(c: OfficialContactChannel, now = Date.now()): boolean {
  const checked = Date.parse(c.verifiedAt || '');
  return c.active && c.verificationStatus === 'verified' && Number.isFinite(checked) && checked <= now && now - checked < 90 * 86400000;
}
export function httpsContactURL(value: string): string | null {
  try { const u = new URL(value); return u.protocol === 'https:' && !u.username && !u.password ? value : null; } catch { return null; }
}
// Open a destination only. Never put report content or attachments into a URL.
export function contactHref(c: OfficialContactChannel): string | null {
  if (!contactFresh(c)) return null;
  switch (c.kind) {
    case 'phone': return /^(\+[1-9]\d{7,14}|\d{3,6}|18[06]0\d{6,9})$/.test(c.value) ? `tel:${c.value}` : null;
    case 'whatsapp': return /^\+[1-9]\d{7,14}$/.test(c.value) ? `https://wa.me/${c.value.slice(1)}` : null;
    case 'email': return /^[^\s@,;?&#]+@[^\s@,;?&#]+\.[^\s@,;?&#]+$/.test(c.value) ? `mailto:${c.value}` : null;
    case 'portal': return httpsContactURL(c.value);
    default: return null;
  }
}
export function matchingContactAgencies(agencies: SocialAgency[], report: ContactScope): SocialAgency[] {
  return agencies.filter(a => a.active && a.mappingReady && a.departmentSlugs.includes(report.departmentSlug)
    && (a.scope === 'state' || a.scope === 'national' || (a.districtId === report.districtId && a.districtId > 0 && (a.scope === 'district' || a.localBodyId > 0 && a.localBodyId === report.localBodyId))))
    .map(a => ({ ...a, contacts: (a.contacts || []).filter(c => contactFresh(c) && c.purpose === 'grievance') }))
    .filter(a => a.contacts.length > 0)
    .sort((a, b) => Number(b.scope === 'local_body' || b.scope === 'district') - Number(a.scope === 'local_body' || a.scope === 'district') || a.name.localeCompare(b.name));
}
