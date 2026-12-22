import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { BehaviorSubject, of } from 'rxjs';
import type { WardPlace } from '../../core/wards/ward.models';
import { WardPlaceComponent } from './ward-place.component';
import { daysLeft, hitParams, longDate } from './ward-text';

const i18n = (lang: 'en' | 'ta') => ({
  lang: () => lang,
  t: (k: string) => k,
  tf: (k: string, p: Record<string, string | number>) => k.replace(/\{(\w+)\}/g, (_, x: string) => String(p[x])),
  pick: (en: string, ta?: string | null) => (lang === 'ta' && ta ? ta : en),
}) as never;

const base = { district: 'Vellore', districtLocal: 'வேலூர்', districtSlug: 'vellore', openReports: 0, checkedOn: '2026-12-22', assemblies: [{ slug: 'ambur', name: 'Ambur', mla: 'A. Member', party: 'X' }] };
const town: WardPlace = {
  ...base, slug: 'ambur-municipality', name: 'Ambur', nameLocal: 'ஆம்பூர்', kind: 'municipality', today: '2026-12-22',
  charge: 'council', from: '2022-03-02', until: '2027-03-01', email: 'commr.ambur@tn.gov.in',
  wards: [{ no: 1, name: 'கா. ஜேசுமேரி', party: 'IND', reservation: 'W', assembly: 'ambur' }, { no: 2, name: '', party: '' }],
};
const union: WardPlace = {
  ...base, slug: 'melur-panchayat-union', name: 'Melur', nameLocal: 'மேலூர்', kind: 'panchayat_union', today: '2027-01-30',
  charge: 'officer', from: '2026-10-20', until: '2027-04-19', division: 'Madurai North', newUntil: '2027-01-26',
  order: { number: 'G.O. 166', date: '2026-10-19', url: 'https://example.test/166' },
  panchayats: [{ lgd: 225314, name: 'Arittapatti' }, { name: 'Newville', isNew: true }],
};

describe('ward text', () => {
  it('writes dates and the days that are left', () => {
    expect(longDate('2027-03-01', i18n('en'))).toBe('1 March 2027');
    expect(longDate('', i18n('en'))).toBe('');
    expect(daysLeft('2026-12-22', '2027-03-01', i18n('en'))).toBe('69 days left');
    expect(daysLeft('2027-03-01', '2027-03-01', i18n('en'))).toBe('Last day');
    expect(daysLeft('2027-03-02', '2027-03-01', i18n('en'))).toBe('');
  });

  it('carries the ward or the village into the link', () => {
    expect(hitParams({ kind: 'corporation', slug: 'm', name: 'M', district: 'M', ward: 52 })).toEqual({ ward: '52' });
    expect(hitParams({ kind: 'village', slug: 'm', name: 'Newville', district: 'M' })).toEqual({ village: 'Newville' });
    expect(hitParams({ kind: 'corporation', slug: 'm', name: 'M', district: 'M' })).toBeNull();
  });
});

describe('WardPlaceComponent', () => {
  function setup(place: WardPlace, query: Record<string, string> = {}) {
    localStorage.removeItem('tn_my_ward');
    const params = new BehaviorSubject(convertToParamMap(query));
    TestBed.configureTestingModule({
      imports: [WardPlaceComponent],
      providers: [
        provideHttpClient(), provideHttpClientTesting(), provideRouter([]),
        { provide: ActivatedRoute, useValue: { paramMap: of(convertToParamMap({ slug: place.slug })), queryParamMap: params } },
      ],
    });
    const f = TestBed.createComponent(WardPlaceComponent);
    f.detectChanges();
    TestBed.inject(HttpTestingController).expectOne((r) => r.url.endsWith(`/wards/places/${place.slug}`)).flush(place);
    f.detectChanges();
    const text = () => (f.nativeElement as HTMLElement).textContent!.replace(/\s+/g, ' ');
    return { f, params, text };
  }

  it('names the councillor of the chosen ward, and keeps it on the device', () => {
    const { f, params, text } = setup(town, { ward: '1' });
    expect(text()).toContain('The elected council');
    expect(text()).toContain('Until 1 March 2027. 69 days left');
    expect(text()).toContain('Councillor of ward 1Party when electedIndependentReserved forWomen');
    expect(decodeURIComponent(f.componentInstance.share())).toContain('/my-ward/ambur-municipality?ward=1');
    f.componentInstance.keep();
    expect(JSON.parse(localStorage.getItem('tn_my_ward')!)).toMatchObject({ slug: 'ambur-municipality', ward: 1 });
    expect(f.componentInstance.kept()).toBe(true);
    params.next(convertToParamMap({ ward: '2' }));
    f.detectChanges();
    expect(text()).toContain('No councillor was elected here in 2022');
    expect(f.componentInstance.kept()).toBe(false);
  });

  it('stops calling the council in charge once its term is over', () => {
    const { text } = setup({ ...town, today: '2027-03-02', charge: 'ended' }, { ward: '1' });
    expect(text()).toContain('The council’s term is over');
    expect(text()).not.toContain('The elected council');
    expect(text()).toContain('Councillor of ward 1 until 1 March 2027');
  });

  it('gives each village its officer, and says when a new village’s order has run out', () => {
    const { params, f, text } = setup(union, { village: '225314' });
    expect(text()).toContain('Special Officer: Assistant Director (Panchayats and Audit), Madurai North');
    expect(text()).toContain('Special Officer of Arittapatti until 19 April 2027.');
    params.next(convertToParamMap({ village: 'Newville' }));
    f.detectChanges();
    expect(text()).toContain('The order ran until 26 January 2027.');
  });
});
