import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { PLATFORM_ID } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { environment } from '../../../environments/environment';
import { LiveContacts, LiveContactsService, OFFICIAL_CONTACT_PAGES, contactKey, nameKey } from './live-contacts.service';

function setup(platform: 'browser' | 'server' = 'browser') {
  TestBed.configureTestingModule({
    providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), { provide: PLATFORM_ID, useValue: platform }],
  });
  return { service: TestBed.inject(LiveContactsService), http: TestBed.inject(HttpTestingController) };
}

const payload: LiveContacts = {
  sourceName: 'Tamil Nadu Police',
  sourceUrl: OFFICIAL_CONTACT_PAGES.police,
  fetchedAt: '2026-11-15T05:00:00Z',
  stale: false,
  contacts: [
    { name: 'Arun Kumar S', designation: 'COMMISSIONER OF POLICE', phone: '9000000123', email: 'cop@example.gov.in', key: 'arunkumars|commissionerofpolice', office: 'TEST CITY' },
    { name: 'Meena R', designation: 'INSPECTOR OF POLICE', phone: '9000000456', key: 'meenar|inspectorofpolice', office: 'NORTH' },
    { name: 'Meena R', designation: 'SUB INSPECTOR', phone: '9000000789', key: 'meenar|subinspector', office: 'EAST' },
  ],
};

describe('nameKey / contactKey (mirror the Go matcher)', () => {
  it('ignores honorifics, cadre tags, punctuation, case and initial order', () => {
    expect(nameKey('Tmt N. Mirunalini, IAS.,')).toBe(nameKey('Mirunalini N'));
    expect(nameKey('Dr K. Senthil Raj, IAS.,')).toBe(nameKey('K. Senthil Raj, IAS'));
    expect(nameKey('A. Kumar')).not.toBe(nameKey('B. Kumar'));
  });

  it('matches the server key format', () => {
    expect(contactKey('S. Arun Kumar', 'Commissioner of Police')).toBe('arunkumars|commissionerofpolice');
  });
});

describe('LiveContactsService', () => {
  let http: HttpTestingController | undefined;
  afterEach(() => http?.verify());

  it('fetches a police unit once and looks officials up by name + designation', () => {
    const t = setup();
    http = t.http;
    const set = t.service.policeUnit(7);
    expect(set.status()).toBe('loading');
    // A second consumer on the same page shares the request.
    expect(t.service.policeUnit(7)).toBe(set);
    t.http.expectOne(`${environment.apiUrl}/contacts/police-units/7`).flush(payload);

    expect(set.status()).toBe('ready');
    expect(set.find('S. Arun Kumar', 'Commissioner of Police')?.phone).toBe('9000000123');
    // Name-only fallback when unambiguous…
    expect(set.find('Arun Kumar S', 'Deputy Commissioner')?.email).toBe('cop@example.gov.in');
    // …but not when the same name carries different numbers.
    expect(set.find('Meena R', 'Head Constable')).toBeUndefined();
    expect(set.find('Meena R', 'Sub Inspector')?.phone).toBe('9000000789');
    expect(set.find('Nobody')).toBeUndefined();
    // A post the source lists once resolves by post when the spellings differ…
    expect(set.find('P. Raman', 'Commissioner of Police')?.phone).toBe('9000000123');
    // …but never without a designation.
    expect(set.find('P. Raman')).toBeUndefined();
    expect(set.sourceUrl()).toBe(OFFICIAL_CONTACT_PAGES.police);
  });

  it('matches by post only for police units, and only a post with one holder', () => {
    const t = setup();
    http = t.http;
    const dsp = { designation: 'DEPUTY SUPERINTENDENT OF POLICE', office: 'X' };
    const police = t.service.policeUnit(8);
    t.http.expectOne(`${environment.apiUrl}/contacts/police-units/8`).flush({
      ...payload,
      contacts: [
        ...payload.contacts,
        { ...dsp, name: 'Kala S', phone: '9000000501', key: 'kalas|deputysuperintendentofpolice' },
        { ...dsp, name: 'Ravi K', phone: '9000000502', key: 'kravi|deputysuperintendentofpolice' },
      ],
    });
    expect(police.find('Someone Else', 'Deputy Superintendent of Police')).toBeUndefined();
    const dept = t.service.department('home');
    t.http.expectOne(`${environment.apiUrl}/contacts/departments/home`).flush(payload);
    expect(dept.find('Someone Else', 'Commissioner of Police')).toBeUndefined();
  });

  it('hits the collector and department endpoints', () => {
    const t = setup();
    http = t.http;
    t.service.collector(3);
    t.service.department('school-education');
    t.http.expectOne(`${environment.apiUrl}/contacts/collectors/3`).flush({ ...payload, contacts: [] });
    t.http.expectOne(`${environment.apiUrl}/contacts/departments/school-education`).flush({ ...payload, contacts: [] });
  });

  it('falls back to the official page on error and retries next time', () => {
    const t = setup();
    http = t.http;
    const set = t.service.collector(5);
    t.http.expectOne(`${environment.apiUrl}/contacts/collectors/5`).flush('boom', { status: 502, statusText: 'Bad Gateway' });
    expect(set.status()).toBe('error');
    expect(set.find('Anyone')).toBeUndefined();
    expect(set.sourceUrl()).toBe(OFFICIAL_CONTACT_PAGES.collectors);
    expect(t.service.collector(5)).not.toBe(set);
    t.http.expectOne(`${environment.apiUrl}/contacts/collectors/5`).flush(payload);
  });

  it('never fetches during server rendering or without a context id', () => {
    const t = setup('server');
    http = t.http;
    const set = t.service.policeUnit(9);
    expect(set.status()).toBe('idle');
    expect(t.service.department('').status()).toBe('idle');
    t.http.expectNone(() => true);
  });
});
