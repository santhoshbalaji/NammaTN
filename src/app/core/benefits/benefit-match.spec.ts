import { type Answers, asked, match, matchAll, offered, tidy } from './benefit-match';
import type { BenefitNeed, BenefitQuestion, BenefitScheme } from './benefits.models';

const t = (en: string) => ({ en, ta: en });
const Q: BenefitQuestion[] = [
  { key: 'age', label: t('Age'), type: 'number' },
  { key: 'gender', label: t('Gender'), type: 'one', options: [{ value: 'woman', label: t('Woman') }, { value: 'man', label: t('Man') }] },
  { key: 'doing', label: t('Work'), type: 'many', options: ['study', 'farmer', 'none'].map((value) => ({ value, label: t(value) })) },
  { key: 'study', label: t('Class'), type: 'one', options: [{ value: 'school', label: t('School') }], when: { q: 'doing', any: ['study'] } },
  { key: 'life', label: t('Life'), type: 'many', options: [{ value: 'widow', label: t('Widow'), genders: ['woman'] }, { value: 'none', label: t('None') }] },
];
const scheme = (needs: BenefitNeed[], over: Partial<BenefitScheme> = {}): BenefitScheme =>
  ({ slug: 's', kind: 'monthly', name: t('S'), get: t('G'), needs, steps: [t('x')], office: t('o'), sources: [], checked: '2026-12-23', ...over });
const verdict = (needs: BenefitNeed[], a: Answers, over?: Partial<BenefitScheme>) => match(scheme(needs, over), a, Q).verdict;

describe('benefit matching', () => {
  const old: BenefitNeed = { q: 'age', min: 60, text: t('60 or older') };
  const widow: BenefitNeed = { q: 'life', any: ['widow'], text: t('A widow') };

  it('says "may" only when every rule is met, both ends of an age included', () => {
    expect(verdict([old], { age: ['60'] })).toBe('may');
    expect(verdict([old], { age: ['59'] })).toBe('no');
    expect(verdict([{ q: 'age', min: 18, max: 40, text: t('18 to 40') }], { age: ['40'] })).toBe('may');
    expect(verdict([{ q: 'age', min: 18, max: 40, text: t('18 to 40') }], { age: ['41'] })).toBe('no');
    expect(verdict([{ q: 'age', max: 5, text: t('Up to 5') }], { age: ['0'] })).toBe('may');
  });

  it('asks to check what was skipped, and never rules it out', () => {
    const m = match(scheme([old, widow]), { age: ['65'] }, Q);
    expect(m.verdict).toBe('check');
    expect(m.met).toEqual([old]);
    expect(m.open).toEqual([widow]);
  });

  it('keeps a scheme to check when the official page is unclear', () => {
    expect(verdict([old], { age: ['65'] }, { unclear: t('No rules published') })).toBe('check');
    expect(verdict([{ q: 'gender', any: ['woman'], maybe: ['man'], text: t('Women') }], { gender: ['man'] })).toBe('check');
  });

  it('decides a question that was not asked by the answer that hid it', () => {
    const school: BenefitNeed = { q: 'study', any: ['school'], text: t('In school') };
    expect(verdict([school], { doing: ['farmer'] })).toBe('no');
    expect(verdict([school], { doing: ['study'] })).toBe('check');
    expect(verdict([school], {})).toBe('check');
  });

  it('meets a rule when any of several answers fits', () => {
    expect(verdict([{ q: 'doing', any: ['farmer'], text: t('A farmer') }], { doing: ['study', 'farmer'] })).toBe('may');
  });

  it('asks and offers only what fits the answers so far, and drops the rest', () => {
    expect(asked(Q[3], {})).toBe(false);
    expect(asked(Q[3], { doing: ['study'] })).toBe(true);
    expect(offered(Q[4], { gender: ['man'] }).map((o) => o.value)).toEqual(['none']);
    expect(offered(Q[4], {}).map((o) => o.value)).toEqual(['widow', 'none']);
    expect(tidy(Q, { gender: ['man'], doing: ['farmer'], study: ['school'], life: ['widow'] })).toEqual({ gender: ['man'], doing: ['farmer'] });
  });

  it('puts the schemes with the fewest open rules first', () => {
    const out = matchAll([scheme([old, widow], { slug: 'two' }), scheme([widow], { slug: 'one' }), scheme([old], { slug: 'open' })], {}, Q);
    expect(out.check.map((m) => m.scheme.slug)).toEqual(['one', 'open', 'two']);
  });
});
