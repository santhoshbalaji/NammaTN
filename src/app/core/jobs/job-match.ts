import { type Answers, type Fit, NONE, type Verdict, coursesOf, fit } from '../benefits/benefit-match';
import type { LocalText } from '../areas/area.models';
import type { BenefitQuestion } from '../benefits/benefits.models';
import { ageFit } from '../exams/exam-match';
import type { JobPost, JobRoute, JobRow } from './jobs.models';

/** The answers to `passed`, the lowest first. */
const LEVELS = ['below8', '8', '10', 'iti', '12', 'diploma', 'degree', 'pg', 'phd'];

/** "Another degree", "Another ITI trade": it may be one that has no answer of its own. */
const OTHER = /(^|-)other(-|$)/;

const worst = (fits: readonly Fit[]): Fit => (fits.includes('no') ? 'no' : fits.includes('unsure') ? 'unsure' : 'yes');

/** An ITI or a diploma is no class 12, and someone with a degree may or may not have a diploma: both are to check. */
function levelFit(route: JobRoute, a: Answers): Fit {
  const passed = a['passed']?.[0];
  const need = route.level;
  if (!need || passed === need) return 'yes';
  if (!passed) return 'unsure';
  if (need === '12' && (passed === 'iti' || passed === 'diploma')) return 'unsure';
  if (LEVELS.indexOf(passed) < LEVELS.indexOf(need)) return 'no';
  // A named course decides on its own.
  return (need === 'iti' || need === 'diploma') && !route.training?.length ? 'unsure' : 'yes';
}

/** Some helper posts are closed to people who studied further. An ITI or a diploma after class 10 may or may not count as more than class 12. */
function mostFit(most: string | undefined, a: Answers): Fit {
  if (!most) return 'yes';
  const passed = a['passed']?.[0];
  if (!passed || (passed === 'diploma' && most !== 'diploma')) return 'unsure';
  return LEVELS.indexOf(passed) > LEVELS.indexOf(most) ? 'no' : 'yes';
}

/** `codes` are what the notice takes; "another degree" may well be one of the related ones. */
function oneOf(codes: readonly string[] | undefined, given: readonly string[] | undefined, similar: boolean): Fit {
  if (!codes?.length) return 'yes';
  if (!given?.length) return 'unsure';
  if (given.some((v) => codes.includes(v))) return 'yes';
  const open = similar ? given.some((v) => v !== NONE) : given.some((v) => OTHER.test(v));
  return open ? 'unsure' : 'no';
}

/** The answer is the least number of years; the next answer says where it ends. */
function yearsFit(need: number | undefined, a: Answers, questions: readonly BenefitQuestion[]): Fit {
  if (!need) return 'yes';
  const given = a['years']?.[0];
  if (!given) return 'unsure';
  if (Number(given) >= need) return 'yes';
  const steps = questions.find((q) => q.key === 'years')?.options?.map((o) => Number(o.value)) ?? [];
  const next = steps.find((n) => n > Number(given));
  return next !== undefined && need < next ? 'unsure' : 'no';
}

export function routeFit(route: JobRoute, a: Answers, questions: readonly BenefitQuestion[]): Fit {
  const similar = !!route.similar;
  let ug = oneOf(route.ug, a['ug'], similar);
  if (ug === 'no' && [...(a['pg'] ?? []), ...(a['phd'] ?? [])].some((v) => route.ug!.includes(v))) ug = 'unsure';
  const courses = coursesOf(a, questions);
  let training = worst([oneOf(route.training, courses, similar), ...(route.with ?? []).map((c) => oneOf([c], courses, false))]);
  if (training === 'no' && !a['training']?.length) training = 'unsure';
  return worst([levelFit(route, a), mostFit(route.most, a), ug, oneOf(route.pg, a['pg'], similar), oneOf(route.phd, a['phd'], similar), oneOf(route.speciality, a['speciality'], similar), training, yearsFit(route.years, a, questions), route.check ? 'unsure' : 'yes']);
}

export interface PostRule {
  text: LocalText;
  /** null: not compared. */
  fit: Fit | null;
}

export interface PostMatch {
  post: JobPost;
  verdict: Verdict;
  rules: PostRule[];
  /**
   * How close the post is to what was studied: from 2 on it names the subject
   * or course (more for a postgraduate one, and for a short list of subjects),
   * 1 the level, 0 asks for less.
   */
  close: number;
}

const ONLY: Record<'woman' | 'man', LocalText> = {
  woman: { en: 'Women only', ta: 'பெண்கள் மட்டும்' },
  man: { en: 'Men only', ta: 'ஆண்கள் மட்டும்' },
};

/** "A; or B": any one is enough. */
function either(routes: readonly JobRoute[]): LocalText {
  const some = routes.slice(0, 3);
  const more = routes.length > 3;
  return {
    en: some.map((r) => r.text.en).join('; or ') + (more ? '; or another way that the notice names' : ''),
    ta: some.map((r) => r.text.ta).join('; அல்லது ') + (more ? '; அல்லது அறிவிப்பில் உள்ள வேறு வழி' : ''),
  };
}

function closeness(route: JobRoute, a: Answers): number {
  const named = [route.speciality, route.phd, route.pg, route.ug, route.training, route.with].find((c) => c?.length);
  if (named) return 2 + (route.level === 'phd' ? 2 : route.pg?.length || route.speciality?.length ? 1 : 0) + 1 / (1 + named.length);
  return route.level && LEVELS.indexOf(route.level) >= Math.min(LEVELS.indexOf(a['passed']?.[0] ?? ''), LEVELS.indexOf('degree')) ? 1 : 0;
}

/** A post against the answers; without answers its rules, not compared. */
export function matchPost(post: JobPost, a: Answers | null, questions: readonly BenefitQuestion[]): PostMatch {
  const rules: PostRule[] = [];
  const routes = post.routes ?? [];
  let close = 0;
  if (routes.length) {
    const fits = routes.map((r) => (a ? routeFit(r, a, questions) : null));
    // The best way in counts, and is the one shown; when none fits, all are.
    const best = (['yes', 'unsure', 'no', null] as const).find((f) => fits.includes(f))!;
    const shown = routes.filter((_, i) => fits[i] === best);
    rules.push({ text: either(shown), fit: best });
    if (a) close = Math.max(...shown.map((r) => closeness(r, a)));
  }
  if (post.age) rules.push({ text: post.age.text, fit: a ? ageFit(post.age, a) : null });
  if (post.gender) rules.push({ text: ONLY[post.gender], fit: a ? fit({ q: 'gender', any: [post.gender], maybe: ['trans'], text: ONLY[post.gender] }, a, questions) : null });
  const compared = rules.map((r) => r.fit ?? 'unsure');
  const all = worst(routes.length ? compared : ['unsure', ...compared]);
  rules.push(...(post.also ?? []).map((text) => ({ text, fit: null })));
  return { post, rules, close, verdict: all === 'yes' ? 'may' : all === 'unsure' ? 'check' : 'no' };
}

/** Where a post goes in the results: for what was studied, for many degrees, to check, or not. */
export type Place = 'own' | 'any' | 'check' | 'no';
export const placeOf = (m: PostMatch): Place => (m.verdict === 'may' ? (m.close >= 2 ? 'own' : 'any') : m.verdict);

/** Of a notice: that of its best post; "check" when nobody has read it. */
export const placeOfJob = (m: JobMatch): Place => (m.posts.length ? placeOf(m.posts[0]) : 'check');

const ORDER: readonly Verdict[] = ['may', 'check', 'no'];
export const better = (x: PostMatch, y: PostMatch) => ORDER.indexOf(x.verdict) - ORDER.indexOf(y.verdict) || y.close - x.close;

export interface JobMatch {
  job: JobRow;
  /** That of the post that fits best; "check" when nobody has read the notice. */
  verdict: Verdict;
  posts: PostMatch[];
}

export function matchJob(job: JobRow, a: Answers | null, questions: readonly BenefitQuestion[]): JobMatch {
  const posts = (job.read?.posts ?? []).map((p) => matchPost(p, a, questions));
  if (a) posts.sort(better);
  return { job, posts, verdict: a && posts.length ? posts[0].verdict : 'check' };
}

/** The best fit first: by verdict, then by how close the best post is to what was studied. */
export const byFit = (x: JobMatch, y: JobMatch) => ORDER.indexOf(x.verdict) - ORDER.indexOf(y.verdict) || (y.posts[0]?.close ?? 0) - (x.posts[0]?.close ?? 0);
