import { describe, expect, it } from 'vitest';
import { contactFresh, contactHref, matchingContactAgencies } from './official-contacts';
import { OfficialContactChannel, SocialAgency } from './social.service';

const contact = (changes: Partial<OfficialContactChannel> = {}): OfficialContactChannel => ({ id: 'complaint', kind: 'whatsapp', label: 'Water complaint service', value: '+919499991916', purpose: 'grievance', instructions: 'For water complaints', sourceUrl: 'https://agency.gov.test/contact', evidenceNote: 'Explicit complaint service', verificationStatus: 'verified', verifiedAt: new Date(Date.now() - 1000).toISOString(), active: true, ...changes });
const agency = (changes: Partial<SocialAgency> = {}): SocialAgency => ({ id: 1, name: 'Water agency', nameTamil: '', kind: 'utility', governmentLevel: 'state', parentName: '', officialWebsite: 'https://agency.gov.test/', departmentSlugs: ['municipal-admin'], scope: 'state', districtId: 0, localBodyId: 0, districtName: '', localBodyName: '', handle: '', verificationStatus: 'unresolved', sourceUrls: [], evidenceNote: '', researchDate: '', active: true, mentionsAllowed: false, notes: '', revision: 1, updatedAt: '', mappingReady: true, contacts: [contact()], ...changes });
describe('official contact destinations', () => {
  it('opens a blank destination without report content or attachments', () => {
    expect(contactHref(contact())).toBe('https://wa.me/919499991916');
    expect(contactHref(contact({ kind: 'email', value: 'dvac@nic.in' }))).toBe('mailto:dvac@nic.in');
    expect(contactHref(contact({ kind: 'phone', value: '1100' }))).toBe('tel:1100');
    expect(contactHref(contact({ kind: 'phone', value: '18004251515' }))).toBe('tel:18004251515');
    expect(contactHref(contact({ kind: 'postal', value: 'Public office, Chennai' }))).toBeNull();
  });
  it('blocks unverified, inactive, malformed and stale destinations', () => {
    for (const c of [contact({ verificationStatus: 'candidate' }), contact({ active: false }), contact({ verifiedAt: 'invalid' }), contact({ verifiedAt: new Date(Date.now() - 91 * 86400000).toISOString() }), contact({ verifiedAt: new Date(Date.now() + 86400000).toISOString() })]) {
      expect(contactFresh(c)).toBe(false); expect(contactHref(c)).toBeNull();
    }
    expect(contactHref(contact({ kind: 'email', value: 'a@b.test?body=report' }))).toBeNull();
    expect(contactHref(contact({ kind: 'portal', value: 'javascript:alert(1)' }))).toBeNull();
    expect(contactHref(contact({ kind: 'portal', value: 'https://user:pass@agency.gov.test/' }))).toBeNull();
  });
  it('routes only current complaint services in the matching department and jurisdiction, independently of X', () => {
    const records = [agency(), agency({ id: 2, scope: 'district', districtId: 7 }), agency({ id: 3, scope: 'district', districtId: 8 }), agency({ id: 4, scope: 'local_body', districtId: 7, localBodyId: 70 }), agency({ id: 5, scope: 'local_body', districtId: 7, localBodyId: 71 }), agency({ id: 6, mappingReady: false }), agency({ id: 7, active: false }), agency({ id: 8, departmentSlugs: ['health'] }), agency({ id: 9, contacts: [contact({ purpose: 'emergency' }), contact({ id: 'enquiry', purpose: 'enquiry' })] }), agency({ id: 10, contacts: [contact({ verificationStatus: 'candidate' })] })];
    expect(matchingContactAgencies(records, { departmentSlug: 'municipal-admin', districtId: 7, localBodyId: 70 }).map(a => a.id)).toEqual([2, 4, 1]);
  });
});
