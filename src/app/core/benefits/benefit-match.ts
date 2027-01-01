import type { BenefitNeed, BenefitOption, BenefitQuestion, BenefitScheme } from './benefits.models';

/** Answers by question key; a skipped question is missing. */
export type Answers = Readonly<Record<string, readonly string[]>>;
export type Fit = 'yes' | 'no' | 'unsure';
/** May qualify, needs checking, or ruled out by an answer. */
export type Verdict = 'may' | 'check' | 'no';

export const NONE = 'none';

/** Whether a question is asked, given the answers so far. */
export function asked(q: BenefitQuestion, a: Answers): boolean {
  return !q.when || !!a[q.when.q]?.some((v) => q.when!.any.includes(v));
}

/** The answers offered: some fit only some people. */
export function offered(q: BenefitQuestion, a: Answers): BenefitOption[] {
  const gender = a['gender']?.[0];
  return (q.options ?? []).filter((o) => !o.genders || !gender || o.genders.includes(gender));
}

/** Drops answers to questions that are no longer asked, or options no longer offered. Answers to other questions stay. */
export function tidy(questions: readonly BenefitQuestion[], a: Answers): Answers {
  const out: Record<string, readonly string[]> = Object.fromEntries(Object.entries(a).filter(([key]) => !questions.some((q) => q.key === key)));
  for (const q of questions) {
    if (!a[q.key]?.length || !asked(q, out)) continue;
    const kept = q.type === 'number' ? a[q.key] : a[q.key].filter((v) => offered(q, out).some((o) => o.value === v));
    if (kept.length) out[q.key] = kept;
  }
  return out;
}

/**
 * The courses someone has: those chosen, and those a chosen degree settles (a
 * B.Sc. nurse has the nursing course). Undefined when nobody knows.
 */
export function coursesOf(a: Answers, questions: readonly BenefitQuestion[]): readonly string[] | undefined {
  const gives = questions.flatMap((q) => (q.key === 'ug' || q.key === 'pg' ? (q.options ?? []).filter((o) => a[q.key]?.includes(o.value)).flatMap((o) => o.gives ?? []) : []));
  const own = a['training'];
  return own?.length ? [...own, ...gives] : gives.length ? gives : undefined;
}

export function fit(need: BenefitNeed, a: Answers, questions: readonly BenefitQuestion[]): Fit {
  const skipped = !a[need.q]?.length;
  const given = need.q === 'training' ? coursesOf(a, questions) : a[need.q];
  // A degree can settle a skipped question, never rule it out.
  if (need.q === 'training' && skipped && given && !given.some((v) => need.any?.includes(v))) return 'unsure';
  if (!given?.length) {
    // Not asked because of an earlier answer (someone who does not study has no
    // class): that answer decides. Skipped: nobody knows.
    const when = questions.find((q) => q.key === need.q)?.when;
    return when && a[when.q]?.length && !a[when.q].some((v) => when.any.includes(v)) ? 'no' : 'unsure';
  }
  if (need.any) {
    if (given.some((v) => need.any!.includes(v))) return 'yes';
  } else {
    const n = Number(given[0]);
    if (n >= (need.min ?? 0) && n <= (need.max || Infinity)) return 'yes';
  }
  return given.some((v) => need.maybe?.includes(v)) ? 'unsure' : 'no';
}

export interface Match {
  scheme: BenefitScheme;
  verdict: Verdict;
  /** Rules the answers meet, and those they leave open. */
  met: BenefitNeed[];
  open: BenefitNeed[];
}

export function match(scheme: BenefitScheme, a: Answers, questions: readonly BenefitQuestion[]): Match {
  const fits = scheme.needs.map((n) => fit(n, a, questions));
  const at = (f: Fit) => scheme.needs.filter((_, i) => fits[i] === f);
  const verdict = fits.includes('no') ? 'no' : fits.includes('unsure') || scheme.unclear ? 'check' : 'may';
  return { scheme, verdict, met: at('yes'), open: at('unsure') };
}

/** Every scheme with its verdict; those with the fewest open rules first among the ones to check. */
export function matchAll(schemes: readonly BenefitScheme[], a: Answers, questions: readonly BenefitQuestion[]): Record<Verdict, Match[]> {
  const out: Record<Verdict, Match[]> = { may: [], check: [], no: [] };
  for (const s of schemes) {
    const m = match(s, a, questions);
    out[m.verdict].push(m);
  }
  out.check.sort((x, y) => x.open.length - y.open.length);
  return out;
}
