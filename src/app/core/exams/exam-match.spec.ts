import type { Answers } from '../benefits/benefit-match';
import { ageFit, matchExam } from './exam-match';
import type { Exam, ExamAge } from './exams.models';

const t = (en: string) => ({ en, ta: en });
const fits = (age: ExamAge, community: string | null, passed: string | null, ages: number[]) =>
  ages.map((n) => ageFit(age, { age: [String(n)], ...(community && { community: [community] }), ...(passed && { passed: [passed] }) } as Answers));

describe('exam age limits', () => {
  const group4: ExamAge = { min: 18, others: 32, bc: 34, sc: 37, noLimitAbove10: true, text: t('') };

  it('gives women their own higher limit', () => {
    const age = { min: 18, others: 36, bc: 39, sc: 41, women: 46, text: { en: '', ta: '' } };
    const at = (n: string, gender?: string) => ageFit(age, { age: [n], community: ['bc'], ...(gender && { gender: [gender] }) } as Answers);
    expect([at('44', 'woman'), at('44', 'man'), at('44'), at('30'), at('47', 'woman')]).toEqual(['yes', 'no', 'unsure', 'yes', 'no']);
  });

  it('uses the limit of the community, and asks to check at the edge', () => {
    expect(fits(group4, 'other', '10', [16, 17, 18, 31, 32, 33])).toEqual(['no', 'unsure', 'yes', 'yes', 'unsure', 'no']);
    expect(fits(group4, 'bc', '10', [33, 34, 35])).toEqual(['yes', 'unsure', 'no']);
    expect(fits(group4, 'sc', '10', [36, 37, 38])).toEqual(['yes', 'unsure', 'no']);
  });

  it('knows no limit below 60 for some who passed more than class 10', () => {
    expect(fits(group4, 'bc', 'degree', [45, 59, 60])).toEqual(['yes', 'yes', 'no']);
    expect(fits(group4, 'other', 'degree', [45])).toEqual(['no']);
  });

  it('says "check" when only some posts take that age', () => {
    const some: ExamAge = { ...group4, someOthers: 36, someOwn: 40 };
    expect(fits(some, 'bc', '10', [33, 35, 39, 41])).toEqual(['yes', 'unsure', 'unsure', 'no']);
    expect(fits(some, 'other', 'degree', [33, 36, 37])).toEqual(['unsure', 'unsure', 'no']);
    expect(fits(some, null, '10', [40, 41])).toEqual(['unsure', 'no']);
  });

  it('says "check" when a skipped answer decides', () => {
    expect(ageFit(group4, {})).toBe('unsure');
    expect(fits(group4, null, '10', [31, 33, 36, 38])).toEqual(['yes', 'unsure', 'unsure', 'no']);
    expect(fits(group4, null, null, [45, 60])).toEqual(['unsure', 'no']);
    expect(fits(group4, 'bc', null, [30, 45])).toEqual(['yes', 'unsure']);
  });

  it('reads a missing limit as none', () => {
    expect(fits({ min: 21, others: 39, text: t('') }, 'sc', 'degree', [50, 59, 60])).toEqual(['yes', 'yes', 'no']);
  });

  it('gives the verdict with the reasons', () => {
    const exam = { slug: 'x', kind: 'state', name: t('X'), posts: t(''), age: group4, needs: [{ q: 'passed', any: ['degree'], text: t('A degree') }], stages: [], apply: { label: t(''), url: '' }, notice: { label: t(''), url: '' }, open: [], ahead: [] } as Exam;
    const questions = [{ key: 'passed', type: 'one' as const, label: t('') }];
    expect(matchExam(exam, { age: ['25'], community: ['bc'], passed: ['degree'] }, questions).verdict).toBe('may');
    expect(matchExam(exam, { age: ['25'], community: ['bc'] }, questions).verdict).toBe('check');
    const no = matchExam(exam, { age: ['25'], community: ['bc'], passed: ['10'] }, questions);
    expect([no.verdict, ...no.rules.map((r) => r.fit)]).toEqual(['no', 'yes', 'no']);
    expect(matchExam({ ...exam, unclear: t('Old notice') }, { age: ['25'], community: ['bc'], passed: ['degree'] }, questions).verdict).toBe('check');
  });
});
