import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { LiveContactSet, LiveContactsService } from '../../core/live-contacts/live-contacts.service';
import { PoliceOfficer, PoliceUnit } from '../../core/police/police.models';
import { PoliceService } from '../../core/police/police.service';
import { PoliceOfficeDetailComponent } from './police-office-detail.component';

const officer = (id: number, name: string, designation: string, rankAbbr: string, rankOrder: number, station = ''): PoliceOfficer =>
  ({ id, name, designation, rankAbbr, rankOrder, isCommand: rankOrder < 50, isIps: false, station }) as PoliceOfficer;

function page() {
  const officers = [
    ...Array.from({ length: 20 }, (_, i) => officer(100 + i, `Officer ${i}`, 'Station House Officer', '', 99, `Place ${i}`)),
    officer(1, 'K. SHANMUGAM', 'SUPERINTENDENT OF POLICE', 'SP', 5),
    officer(2, 'A. Ravi', 'DEPUTY SUPERINTENDENT OF POLICE', 'DSP', 20, 'Jayankondam'),
  ];
  const unit = { id: 7, name: 'ARIYALUR', unitType: 'District', officers, officerCount: 22, commandCount: 2, ipsCount: 0, stationCount: 0 } as unknown as PoliceUnit;
  TestBed.configureTestingModule({
    imports: [PoliceOfficeDetailComponent],
    providers: [
      provideRouter([]),
      { provide: ActivatedRoute, useValue: { snapshot: { paramMap: convertToParamMap({ id: '7' }) } } },
      { provide: PoliceService, useValue: { unit: () => of(unit), stations: () => of([]) } },
      { provide: LiveContactsService, useValue: { policeUnit: () => new LiveContactSet('', true) } },
    ],
  });
  const f = TestBed.createComponent(PoliceOfficeDetailComponent);
  f.detectChanges();
  return f.componentInstance;
}

describe('PoliceOfficeDetailComponent officers', () => {
  it('lists every rank, most senior first, and opens a long rank on its first names', () => {
    const c = page();
    expect(c.rankGroups().map((g) => [g.title, g.officers.length])).toEqual([
      ['Superintendent of Police', 1], ['Deputy Superintendent of Police', 1], ['Station House Officer', 20],
    ]);
    const sho = c.rankGroups()[2];
    expect(c.isOpen(sho)).toBe(false);
    c.open(sho.key);
    expect(c.isOpen(sho)).toBe(true);
  });

  it('finds an officer by name, rank or place', () => {
    const c = page();
    const names = (q: string) => {
      c.query.set(q);
      return c.rankGroups().flatMap((g) => g.officers.map((o) => o.name));
    };
    expect(names('shanm')).toEqual(['K. SHANMUGAM']);
    expect(names('dsp jayan')).toEqual(['A. Ravi']);
    expect(names('place 13')).toEqual(['Officer 13']);
    expect(names('inspector')).toHaveLength(20);
    expect(names('sho place 13')).toEqual(['Officer 13']);
    expect(names('nobody')).toEqual([]);
    expect(c.found()).toBe(0);
  });
});
