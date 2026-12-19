import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import { PetitionContext } from '../../core/petitions/petition.service';
import { PetitionContextComponent, routerTarget } from './petition-context.component';
import { PETITIONS_TA } from './petitions.i18n';

const context = (over: Partial<PetitionContext> = {}): PetitionContext => ({
  decides: [
    { role: 'department', name: 'Health and Family Welfare Department', nameLocal: 'மருத்துவம் மற்றும் மக்கள் நல்வாழ்வுத் துறை', link: '/departments/health', sourceUrl: 'https://www.tn.gov.in/secret_to_govt.php' },
    { role: 'minister', name: 'K. G. Arunraj', office: 'Minister for Health, Medical Education and Family Welfare', link: '/government/ministers/k-g-arunraj', sourceUrl: 'https://www.tn.gov.in/minister_list.php', asOf: '2026-10-13' },
    { role: 'collector', name: 'S. Malathi Helen', office: 'District Collector', place: 'Chennai', placeLocal: 'சென்னை', link: '/districts/chennai', sourceUrl: 'https://www.tn.gov.in/district_collector.php', asOf: '2026-12-17' },
    { role: 'mlas', name: 'Chennai', nameLocal: 'சென்னை', place: 'Chennai', placeLocal: 'சென்னை', count: 16, link: '/assemblies?district=Chennai', sourceUrl: 'https://www.assembly.tn.gov.in/' },
  ],
  panels: [{
    topic: 'health', title: 'Government health facilities by type', titleLocal: 'வகை வாரியாக அரசு மருத்துவ நிலையங்கள்',
    asOf: '2026-10-13', sourceUrl: 'https://tngis.tn.gov.in/tngismaps/wfs?typeName=generic_viewer%3Aall_health_facilities',
    sourceName: 'TNGIS, Government of Tamil Nadu', link: '/hospitals?district=3',
    columns: [{ label: 'Type', labelLocal: 'வகை' }, { label: 'Facilities', labelLocal: 'நிலையங்கள்', numeric: true }],
    rows: [['Primary health centre', '143'], ['Community health centre', '16']],
    rowsLocal: [['ஆரம்ப சுகாதார நிலையம்', '143'], ['சமுதாய சுகாதார நிலையம்', '16']],
  }],
  petitions: [{ id: 9, title: 'Night doctors in every PHC', signatureCount: 41, districtName: '', statewide: true }],
  reports: [{ id: 77, title: 'No doctor at the PHC on Sunday', status: 'verified' }],
  links: [],
  ...over,
});

function setup() {
  TestBed.configureTestingModule({ providers: [provideHttpClient(withXhr()), provideHttpClientTesting(), provideRouter([])] });
  const http = TestBed.inject(HttpTestingController);
  const f = TestBed.createComponent(PetitionContextComponent);
  f.componentRef.setInput('petitionId', 3);
  f.detectChanges();
  return { f, http };
}

async function settle(f: ComponentFixture<unknown>): Promise<HTMLElement> {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
  return f.nativeElement as HTMLElement;
}

afterEach(() => TestBed.resetTestingModule());

describe('petition information page', () => {
  it('asks the context route and shows the four sections as h2s, tables under h3s', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/petitions/3/context')).flush(context());
    const el = await settle(f);
    expect([...el.querySelectorAll('h2')].map((h) => h.textContent?.trim())).toEqual([
      'Who decides', 'Official information', 'Related petitions', 'Public reports',
    ]);
    expect(el.querySelector('h1')).toBeNull();
    expect(el.querySelector('[role="heading"][aria-level="3"]')?.textContent).toContain('Health and Family Welfare Department');
    expect(el.querySelector('h3')?.textContent).toContain('Government health facilities by type');
    expect(el.textContent).toContain('Government health facilities by type');
    expect(el.querySelector('ui-data-table')?.textContent).toContain('Primary health centre');
    expect(el.textContent).toContain('MLAs of Chennai district');
    expect(el.textContent).toContain('16 constituencies');
    expect(el.textContent).toContain('District Collector, Chennai');
  });

  it('dates the minister and collector, and links the in-app directories', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/context')).flush(context());
    const el = await settle(f);
    expect(el.textContent).toContain('As of 13 Oct 2026');
    expect(el.textContent).toContain('As of 17 Dec 2026');
    const hrefs = [...el.querySelectorAll('a')].map((a) => a.getAttribute('href'));
    expect(hrefs).toContain('/government/ministers/k-g-arunraj');
    expect(hrefs).toContain('/districts/chennai');
    expect(hrefs).toContain('/assemblies?district=Chennai');
    expect(hrefs).toContain('/hospitals?district=3');
    expect(hrefs).toContain('/makkal-arangam/9');
    expect(hrefs).toContain('/issues/77');
  });

  it('gives every official table its as-of date and official source', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/context')).flush(context());
    const el = await settle(f);
    const notes = [...el.querySelectorAll('ui-source-note')];
    const tableNote = notes.find((n) => n.textContent?.includes('TNGIS'));
    expect(tableNote?.textContent).toContain('13 Oct 2026');
    expect(tableNote?.querySelector('a[target="_blank"]')?.getAttribute('href')).toContain('https://tngis.tn.gov.in/');
    expect(notes.some((n) => n.textContent?.includes('Council of Ministers'))).toBe(true);
  });

  it('says "No official record linked yet" for an empty section', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/context')).flush(context({ decides: [], panels: [], petitions: [], reports: [] }));
    const el = await settle(f);
    expect(el.querySelectorAll('.pc-empty').length).toBe(4);
    expect(el.textContent).toContain('No official record linked yet');
    expect(el.textContent).toContain('No related petitions yet.');
  });

  it('shows approved official links with their source and date, the in-app ones linked', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/context')).flush(context({
      panels: [],
      links: [
        { id: 1, kind: 'hospital', relation: 'serves_area', title: 'Government Hospital, Karur', titleLocal: 'அரசு மருத்துவமனை, கரூர்',
          place: 'Karur', placeLocal: 'கரூர்', url: '/hospitals/120', sourceUrl: 'https://tnhealth.tn.gov.in/', sourceTitle: 'Directorate of Public Health', asOf: '2026-10-13' },
        { id: 2, kind: 'policy_table', relation: 'related_programme', title: 'Doctors in position', page: '10',
          url: 'https://cms.tn.gov.in/x.pdf#page=12', sourceUrl: 'https://cms.tn.gov.in/x.pdf' },
        { id: 3, kind: 'commitment', relation: 'related_programme', title: 'Doctors in every PHC', status: 'in_progress', target: 'All PHCs by 2027',
          url: '/announcements?type=commitment&department=health', sourceUrl: 'https://www.tn.gov.in/' },
      ],
    }));
    const el = await settle(f);
    expect([...el.querySelectorAll('h3')].map((h) => h.textContent?.trim())).toContain('Official links');
    expect(el.textContent).toContain('Government Hospital, Karur');
    expect(el.textContent).toContain('Serves this area');
    expect(el.textContent).toContain('Health facility');
    expect(el.textContent).toContain('Page 10');
    expect(el.textContent).toContain('Target: All PHCs by 2027');
    expect(el.textContent).toContain('In progress');
    expect(el.textContent).toContain('13 Oct 2026');
    expect(el.textContent).not.toContain('No official record linked yet');
    const hrefs = [...el.querySelectorAll('a')].map((a) => a.getAttribute('href'));
    expect(hrefs).toContain('/hospitals/120');
    expect(hrefs).toContain('/announcements?type=commitment&department=health');
    expect(hrefs).toContain('https://tnhealth.tn.gov.in/');
    expect(hrefs).toContain('https://cms.tn.gov.in/x.pdf#page=12');
    expect(el.textContent).not.toMatch(/₹|Rs\.?\s?\d|crore|கோடி|ரூ\./);
  });

  it('shows nothing for a petition the viewer may not see', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/context')).flush({ error: 'petition not found' }, { status: 404, statusText: 'Not Found' });
    const el = await settle(f);
    expect(el.textContent?.trim()).toBe('');
  });

  it('never shows money', async () => {
    const { f, http } = setup();
    http.expectOne((r) => r.url.endsWith('/context')).flush(context());
    const el = await settle(f);
    expect(el.textContent).not.toMatch(/₹|Rs\.?\s?\d|crore|கோடி|ரூ\./);
  });

  it('has a Tamil entry for every string it shows', () => {
    for (const key of [
      'Who decides', 'Official information', 'Related petitions', 'No official record linked yet', 'No related petitions yet.',
      'No public reports here yet.', 'MLAs of {district} district', 'MLAs of all of Tamil Nadu', '{count} constituencies',
      'District Collector, {district}', 'As of {date}', 'Full directory', 'TNGIS, Government of Tamil Nadu',
      'Council of Ministers', 'District Collectors', 'Legislative Assembly', 'Department directory', 'MLAs',
      'Could not load the official information.', 'Showing the first {n} records. The full directory has the rest.',
      'Official links', 'Records and pages a NammaTN admin checked and linked to this petition.', 'Target: {target}',
      'Page {page}', 'Open the document', 'Official source',
    ]) {
      expect(PETITIONS_TA[key], key).toBeTruthy();
    }
  });
});

describe('routerTarget', () => {
  it('splits an in-app link into a path and a query, and refuses anything else', () => {
    expect(routerTarget('/assemblies?district=Chennai')).toEqual({ path: '/assemblies', query: { district: 'Chennai' } });
    expect(routerTarget('/departments/health')).toEqual({ path: '/departments/health', query: null });
    expect(routerTarget('https://example.com')).toBeNull();
    expect(routerTarget('//example.com')).toBeNull();
    expect(routerTarget('')).toBeNull();
  });
});
