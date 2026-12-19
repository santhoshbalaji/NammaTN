import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { AdminSocialDirectoryComponent } from './admin-social-directory.component';
import { SocialAgency } from '../../core/social/social.service';

describe('Government X directory', () => {
  afterEach(() => { TestBed.inject(HttpTestingController).verify(); TestBed.resetTestingModule(); });
  const record = (overrides: Partial<SocialAgency> = {}): SocialAgency => ({ id: 1, name: 'Fixture City Corporation', nameTamil: '', kind: 'municipal_corporation', governmentLevel: 'local', parentName: '', officialWebsite: 'https://city.gov.test/', departmentSlugs: ['municipal-admin'], scope: 'local_body', districtId: 1, localBodyId: 10, districtName: 'Chennai', localBodyName: 'Fixture City', handle: 'FixtureCity', verificationStatus: 'verified', sourceUrls: ['https://city.gov.test/accounts'], evidenceNote: 'Official footer account link.', researchDate: '2026-09-21', verifiedAt: new Date().toISOString(), active: true, mentionsAllowed: false, notes: '', revision: 1, updatedAt: new Date().toISOString(), mappingReady: true, ...overrides });
  function setup() {
    TestBed.configureTestingModule({ imports: [AdminSocialDirectoryComponent], providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
    const f = TestBed.createComponent(AdminSocialDirectoryComponent); f.detectChanges();
    const http = TestBed.inject(HttpTestingController);
    http.expectOne('/api/v1/admin/social/directory').flush({ researchDate: '2026-09-21', coverage: 'Fixture records', agencies: [record(), record({ id: 2, name: 'Fixture Water Board', kind: 'board', handle: '', verificationStatus: 'unresolved', verifiedAt: undefined, departmentSlugs: ['water-resources'], mappingReady: false })] });
    http.expectOne('/api/v1/departments/catalog').flush([{ id: 'municipal-admin', name: 'Municipal Administration' }, { id: 'water-resources', name: 'Water Resources' }]);
    http.expectOne('/api/v1/jurisdiction/districts').flush([{ id: 1, name: 'Chennai' }]);
    f.detectChanges(); return { f, http, c: f.componentInstance };
  }
  it('filters real agency rows by handle, type, verification and department without inventing accounts', () => {
    const { f, c } = setup();
    expect(c.counts()).toMatchObject({ total: 2, verified: 1, unresolved: 1 });
    c.search.set('fixturecity'); expect(c.filtered().map(a => a.id)).toEqual([1]);
    c.search.set(''); c.statusFilter.set('unresolved'); expect(c.filtered().map(a => a.id)).toEqual([2]);
    c.statusFilter.set(''); c.departmentFilter.set('water-resources'); expect(c.filtered().map(a => a.id)).toEqual([2]);
    c.departmentFilter.set(''); c.kindFilter.set('municipal_corporation'); f.detectChanges();
    expect(f.nativeElement.textContent).toContain('@FixtureCity'); expect(f.nativeElement.textContent).not.toContain('Fixture Water Board');
  });
  it('preserves revision and keeps verification renewal and mention permission explicit when editing', () => {
    const { c, http } = setup(); c.edit(c.agencies()[0]); http.expectOne('/api/v1/admin/social/directory/1/history').flush([]);
    expect(c.verifyNow).toBe(false); expect(c.form?.mentionsAllowed).toBe(false);
    c.toggleDepartment('water-resources', true); c.toggleDepartment('water-resources', true); c.save();
    const req = http.expectOne('/api/v1/admin/social/directory');
    expect(req.request.method).toBe('POST'); expect(req.request.body).toMatchObject({ id: 1, revision: 1, verifyNow: false, mentionsAllowed: false, departmentSlugs: ['municipal-admin', 'water-resources'] });
    req.flush({ ...req.request.body, revision: 2 }); http.expectOne('/api/v1/admin/social/directory/1/history').flush([]);
    expect(c.form?.revision).toBe(2); expect(c.agencies()).toHaveLength(2);
  });
  it('retains the edit and explains a concurrent-update conflict', () => {
    const { c, http } = setup(); c.edit(c.agencies()[0]); http.expectOne('/api/v1/admin/social/directory/1/history').flush([]);
    c.form!.name = 'My unsaved correction'; c.save();
    http.expectOne('/api/v1/admin/social/directory').flush({ error: 'conflict' }, { status: 409, statusText: 'Conflict' });
    expect(c.error()).toContain('Another administrator'); expect(c.form?.name).toBe('My unsaved correction'); expect(c.saving()).toBe(false);
  });
  it('starts a new unresolved record and clears source confirmation when downgraded', () => {
    const { c, http } = setup(); c.add();
    expect(c.form).toMatchObject({ id: 0, handle: '', verificationStatus: 'unresolved', mentionsAllowed: false });
    http.expectNone(r => r.method === 'POST');
    c.verifyNow = true; c.form!.verificationStatus = 'candidate'; c.verificationChanged();
    expect(c.verifyNow).toBe(false);
  });
  it('keeps contact editing, confirmation and removal explicit and filters channel purpose together', () => {
    const { c, f, http } = setup(); c.edit(c.agencies()[0]); http.expectOne('/api/v1/admin/social/directory/1/history').flush([]);
    c.addContact(); const channel = c.form!.contacts![0]; f.changeDetectorRef.markForCheck(); f.detectChanges();
    expect(channel).toMatchObject({ verificationStatus: 'candidate', purpose: 'enquiry', verifyNow: false });
    Object.assign(channel, { kind: 'email', value: 'office@city.gov.test', label: 'Office enquiries', sourceUrl: 'https://city.gov.test/contact', evidenceNote: 'Published office email', verificationStatus: 'verified', verifyNow: true });
    f.changeDetectorRef.markForCheck(); f.detectChanges(); expect(f.nativeElement.querySelector('details.contact-editor').open).toBe(true);
    c.save(); const req = http.expectOne('/api/v1/admin/social/directory');
    expect(req.request.body.contacts[0]).toMatchObject({ purpose: 'enquiry', verifyNow: true });
    req.flush({ ...req.request.body, revision: 2, contacts: [{ ...channel, verifyNow: false, verifiedAt: new Date().toISOString() }] }); http.expectOne('/api/v1/admin/social/directory/1/history').flush([]);
    c.contactFilter.set('email'); c.purposeFilter.set('grievance'); expect(c.filtered()).toHaveLength(0);
    c.purposeFilter.set('enquiry'); expect(c.filtered().map(a => a.id)).toEqual([1]);
    c.contactChanged(c.form!.contacts![0]); expect(c.form!.contacts![0].verifiedAt).toBeUndefined();
    c.removeContact(channel.id); expect(c.form!.contacts).toHaveLength(0);
    http.expectNone(r => r.method === 'POST');
  });
});
