import { type Answers, type Fit, type Verdict, fit } from '../benefits/benefit-match';
import type { LocalText } from '../areas/area.models';
import type { BenefitQuestion } from '../benefits/benefits.models';
import type { Exam, ExamAge } from './exams.models';

/** "No limit" is below 60: fine at 59, not at 60. */
const NO_LIMIT = 59.5;
const ABOVE_10 = ['12', 'iti', 'diploma', 'degree', 'pg', 'phd'];

/** The limits that may apply, by what was answered. */
function limits(age: ExamAge, a: Answers): number[] {
  const may = byCommunity(age, a);
  if (!age.women) return may;
  const women = may.map((n) => Math.max(n, age.women!));
  const gender = a['gender']?.[0];
  return gender === 'man' ? may : gender === 'woman' ? women : [...may, ...women];
}

function byCommunity(age: ExamAge, a: Answers): number[] {
  const others = age.others || NO_LIMIT;
  const community = a['community']?.[0];
  if (community === 'other') return [others];
  const passed = a['passed']?.[0];
  const set = community === 'sc' || community === 'st' ? [age.sc] : community ? [age.bc] : [age.bc, age.sc];
  const own = set.map((n) => n || NO_LIMIT);
  if (age.noLimitAbove10 && (!passed || ABOVE_10.includes(passed))) {
    if (passed) own.fill(NO_LIMIT);
    else own.push(NO_LIMIT);
  }
  return community ? own : [others, ...own];
}

/** Below this age some posts of the exam are still open; 0 when all have the same limit. */
function someLimit(age: ExamAge, a: Answers): number {
  const community = a['community']?.[0];
  const others = age.someOthers ?? 0;
  const own = age.someOwn ?? 0;
  return !community ? Math.max(others, own) : community === 'other' ? others : own;
}

/**
 * The age rule. Ages count on 1 July of the notice's year, so someone a year
 * short, or exactly at the limit, or young enough for some of the posts, is told to check.
 */
export function ageFit(age: ExamAge, a: Answers): Fit {
  const given = a['age']?.[0];
  if (!given) return 'unsure';
  const n = Number(given);
  const min = age.min ?? 18;
  if (n < min - 1) return 'no';
  const may = limits(age, a);
  if (n > Math.max(...may)) return n <= someLimit(age, a) ? 'unsure' : 'no';
  return n >= min && n < Math.min(...may) ? 'yes' : 'unsure';
}

export interface ExamRule {
  text: LocalText;
  fit: Fit;
}

export interface ExamMatch {
  exam: Exam;
  verdict: Verdict;
  rules: ExamRule[];
}

export function matchExam(exam: Exam, a: Answers, questions: readonly BenefitQuestion[]): ExamMatch {
  const rules = [{ text: exam.age.text, fit: ageFit(exam.age, a) }, ...exam.needs.map((n) => ({ text: n.text, fit: fit(n, a, questions) }))];
  const has = (f: Fit) => rules.some((r) => r.fit === f);
  return { exam, rules, verdict: has('no') ? 'no' : has('unsure') || exam.unclear ? 'check' : 'may' };
}
