import { demandMeta, demandName } from './budget-demand-names';

describe('demandName', () => {
  it('title-cases the book title and drops the department wording around it', () => {
    expect(demandName('FISHERIES AND FISHERMEN WELFARE (Animal Husbandry, Dairying, Fisheries and Fishermen Welfare Department)'))
      .toBe('Fisheries and Fishermen Welfare');
    expect(demandName('PENSION AND OTHER RETIREMENT BENEFITS')).toBe('Pension and Other Retirement Benefits');
    expect(demandName('SCHOOL EDUCATION DEPARTMENT')).toBe('School Education');
    expect(demandName('DEPARTMENT FOR THE WELFARE OF DIFFERENTLY ABLED PERSONS')).toBe('Welfare of Differently Abled Persons');
    expect(demandName('PUBLIC DEPARTMENT')).toBe('Public Department');
  });

  it('gives the Tamil name in Tamil, and the English one when there is none', () => {
    expect(demandName('SCHOOL EDUCATION DEPARTMENT', 'ta')).toBe('பள்ளிக் கல்வி');
    expect(demandName('A NEW DEMAND', 'ta')).toBe('A New Demand');
  });
});

describe('demandMeta', () => {
  it('names the demand, the year and the amount', () => {
    const i18n = { t: (k: string) => k, tf: (k: string, p: Record<string, string | number>) => k.replace(/\{(\w+)\}/g, (_, n) => String(p[n])) };
    const meta = demandMeta(i18n, { demandNo: 43, demandTitle: 'SCHOOL EDUCATION DEPARTMENT', bookTotal: 44527.37 } as never);
    expect(meta.title).toBe('School Education budget 2026-27, Tamil Nadu');
    expect(meta.description).toContain('School Education in the Tamil Nadu budget 2026-27: ₹44,527 cr in the revised budget.');
    expect(meta.url).toBe('/budget/demands/43');
  });
});
