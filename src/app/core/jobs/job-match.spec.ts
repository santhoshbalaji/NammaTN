import type { Answers } from '../benefits/benefit-match';
import type { BenefitQuestion } from '../benefits/benefits.models';
import { matchJob, matchPost, routeFit } from './job-match';
import type { JobPost, JobRoute, JobRow } from './jobs.models';

const t = (en: string) => ({ en, ta: en });
const opts = (...values: string[]) => values.map((value) => ({ value, label: t(value) }));
const Q: BenefitQuestion[] = [
  { key: 'age', label: t('Age'), type: 'number' },
  { key: 'ug', label: t('UG'), type: 'many', options: [{ value: 'nursing', label: t('Nursing'), gives: ['nurse'] }, ...opts('law', 'social-work', 'commerce', 'other')] },
  { key: 'pg', label: t('PG'), type: 'many', options: opts('social-work', 'law') },
  { key: 'training', label: t('Course'), type: 'many', options: opts('nurse', 'dmlt', 'none') },
  { key: 'years', label: t('Years'), type: 'one', options: opts('0', '1', '2', '3', '5', '7', '10') },
];
const route = (r: Partial<JobRoute>): JobRoute => ({ text: t('rule'), ...r });
const fit = (r: Partial<JobRoute>, a: Answers) => routeFit(route(r), a, Q);

describe('job matching', () => {
  it('compares levels, and asks to check what the order cannot say', () => {
    const at = (level: string) => ['below8', '8', '10', 'iti', '12', 'diploma', 'degree', 'pg', 'phd'].map((p) => fit({ level }, { passed: [p] })[0]).join('');
    expect(at('8')).toBe('nyyyyyyyy');
    expect(at('12')).toBe('nnnuyuyyy');
    expect(at('iti')).toBe('nnnyuuuuu');
    expect(at('diploma')).toBe('nnnnnyuuu');
    expect(at('degree')).toBe('nnnnnnyyy');
    expect(at('below8')).toBe('yyyyyyyyy');
    expect(fit({ level: 'degree' }, {})).toBe('unsure');
  });

  it('closes a post to people who studied further when the notice does', () => {
    const at = (passed: string) => fit({ level: '8', most: '12' }, { passed: [passed] });
    expect(['below8', '8', 'iti', '12', 'diploma', 'degree', 'phd'].map(at)).toEqual(['no', 'yes', 'yes', 'yes', 'unsure', 'no', 'no']);
    expect(fit({ level: '8', most: '12' }, {})).toBe('unsure');
    expect(fit({ level: 'diploma', most: 'diploma' }, { passed: ['diploma'] })).toBe('yes');
  });

  it('wants the degree the notice names', () => {
    const law = { level: 'degree', ug: ['law'] };
    expect(fit(law, { passed: ['degree'], ug: ['commerce', 'law'] })).toBe('yes');
    expect(fit(law, { passed: ['degree'], ug: ['commerce'] })).toBe('no');
    expect(fit(law, { passed: ['degree'], ug: ['other'] })).toBe('unsure');
    expect(fit(law, { passed: ['degree'] })).toBe('unsure');
    expect(fit(law, { passed: ['pg'], ug: ['commerce'], pg: ['law'] })).toBe('unsure');
    expect(fit({ ...law, similar: true }, { passed: ['degree'], ug: ['commerce'] })).toBe('unsure');
    expect(fit({ level: 'pg', pg: ['social-work'] }, { passed: ['degree'], ug: ['social-work'] })).toBe('no');
  });

  it('counts a degree that includes the course', () => {
    const nurse = { level: 'diploma', training: ['nurse'] };
    expect(fit(nurse, { passed: ['degree'], ug: ['nursing'] })).toBe('yes');
    expect(fit(nurse, { passed: ['degree'], ug: ['nursing'], training: ['none'] })).toBe('yes');
    expect(fit(nurse, { passed: ['degree'], ug: ['law'], training: ['none'] })).toBe('no');
    expect(fit(nurse, { passed: ['degree'], ug: ['law'] })).toBe('unsure');
    expect(fit({ training: ['dmlt'] }, { passed: ['degree'], ug: ['nursing'] })).toBe('unsure');
    expect(fit({ training: ['dmlt'], similar: true }, { training: ['none'] })).toBe('no');
  });

  it('reads years as at least that many', () => {
    const at = (years: number, given: string) => fit({ years }, { years: [given] });
    expect([at(2, '2'), at(2, '1'), at(4, '3'), at(5, '3'), at(1, '0')]).toEqual(['yes', 'no', 'unsure', 'no', 'no']);
  });

  const post = (over: Partial<JobPost>): JobPost => ({ name: t('P'), routes: [route({ level: 'degree' })], ...over });

  it('takes the best way in, and shows that one', () => {
    const p = post({ routes: [route({ level: 'pg', pg: ['social-work'], text: t('MSW') }), route({ level: 'degree', years: 3, text: t('Degree and 3 years') })] });
    const a = { passed: ['degree'], ug: ['law'], years: ['5'] };
    expect(matchPost(p, a, Q)).toMatchObject({ verdict: 'may', rules: [{ text: t('Degree and 3 years'), fit: 'yes' }] });
    expect(matchPost(p, { passed: ['12'] }, Q)).toMatchObject({ verdict: 'no', rules: [{ text: { en: 'MSW; or Degree and 3 years' }, fit: 'no' }] });
  });

  it('counts age and gender, and never says yes without a rule on studies', () => {
    const a = { age: ['30'], passed: ['degree'], gender: ['man'] };
    expect(matchPost(post({ age: { others: 42, bc: 42, sc: 42, text: t('under 42') } }), a, Q).verdict).toBe('may');
    expect(matchPost(post({ age: { others: 28, bc: 28, sc: 28, text: t('under 28') } }), a, Q).verdict).toBe('no');
    expect(matchPost(post({ gender: 'woman' }), a, Q).verdict).toBe('no');
    expect(matchPost(post({ gender: 'woman' }), { ...a, gender: ['trans'] }, Q).verdict).toBe('check');
    expect(matchPost(post({ routes: null, also: [t('See the notice')] }), a, Q)).toMatchObject({ verdict: 'check', rules: [{ fit: null }] });
  });

  it('compares the speciality of a doctor, and puts it before plain MBBS', () => {
    const obg = post({ name: t('Gynaecologist'), routes: [route({ level: 'pg', ug: ['mbbs'], pg: ['medicine-pg'], speciality: ['obg'] })] });
    const any = post({ name: t('Medical officer'), routes: [route({ level: 'degree', ug: ['mbbs'] })] });
    const a = { passed: ['pg'], ug: ['mbbs'], pg: ['medicine-pg'] };
    expect(matchPost(obg, { ...a, speciality: ['ent'] }, Q).verdict).toBe('no');
    expect(matchPost(obg, a, Q).verdict).toBe('check');
    const m = matchJob({ id: 'j', read: { posts: [any, obg] } } as unknown as JobRow, { ...a, speciality: ['obg'] }, Q);
    expect(m.posts.map((p) => p.post.name.en)).toEqual(['Gynaecologist', 'Medical officer']);
  });

  it('asks for all the courses needed besides', () => {
    const p = post({ routes: [route({ level: '10', with: ['typing-tamil', 'typing-english'] })] });
    expect(matchPost(p, { passed: ['10'], training: ['typing-english'] }, Q).verdict).toBe('no');
    expect(matchPost(p, { passed: ['10'], training: ['typing-english', 'typing-tamil'] }, Q).verdict).toBe('may');
    expect(matchPost(p, { passed: ['10'] }, Q).verdict).toBe('check');
  });

  it('leaves open what has no answer of its own', () => {
    const p = post({ routes: [route({ level: 'iti', training: ['iti-fitter'] })] });
    expect(matchPost(p, { passed: ['iti'], training: ['iti-other'] }, Q).verdict).toBe('check');
    expect(matchPost(p, { passed: ['iti'], training: ['iti-welder'] }, Q).verdict).toBe('no');
    expect(matchPost(post({ routes: [route({ level: 'degree', check: true })] }), { passed: ['degree'] }, Q).verdict).toBe('check');
  });

  it('puts the post that names the degree before one that asks for less', () => {
    const posts = [post({ name: t('Helper'), routes: [route({ level: '8' })] }), post({ name: t('Any degree') }), post({ name: t('Lawyer'), routes: [route({ level: 'degree', ug: ['law'] })] })];
    const m = matchJob({ id: 'j', read: { posts } } as unknown as JobRow, { passed: ['degree'], ug: ['law'] }, Q);
    expect(m.posts.map((p) => p.post.name.en)).toEqual(['Lawyer', 'Any degree', 'Helper']);
  });

  it('gives a notice the verdict of its best post, and "check" when nobody has read it', () => {
    const job = (posts?: JobPost[]) => ({ id: 'j', read: posts && { posts } }) as JobRow;
    const posts = [post({ name: t('PG'), routes: [route({ level: 'pg' })] }), post({ name: t('Any') })];
    const m = matchJob(job(posts), { passed: ['degree'] }, Q);
    expect(m.verdict).toBe('may');
    expect(m.posts.map((p) => p.post.name.en)).toEqual(['Any', 'PG']);
    expect(matchJob(job(), { passed: ['degree'] }, Q)).toMatchObject({ verdict: 'check', posts: [] });
    expect(matchJob(job(posts), null, Q).posts.map((p) => p.post.name.en)).toEqual(['PG', 'Any']);
  });
});
