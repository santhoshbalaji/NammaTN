/**
 * What the start page knows about a draft: the choices it offers, the copy kept
 * in `sessionStorage` so a sign-in redirect does not lose it, and the words for
 * each problem the server reports.
 */

export type TriageChoice = 'place' | 'personal' | 'change';

export interface PetitionDraft {
  choice: TriageChoice | '';
  step: 1 | 2;
  title: string;
  body: string;
  /** A district id, "statewide", or '' while unchosen. */
  district: string;
  area: string;
  department: string;
}

const KEY = 'nammatn-petition-draft';

export const EMPTY_DRAFT: PetitionDraft = { choice: '', step: 1, title: '', body: '', district: '', area: '', department: '' };

/** The kept draft, or an empty one. Storage may be blocked or hold anything. */
export function readDraft(): PetitionDraft {
  try {
    const raw = JSON.parse(sessionStorage.getItem(KEY) ?? 'null') as Record<string, unknown> | null;
    if (!raw || typeof raw !== 'object') return { ...EMPTY_DRAFT };
    const text = (key: string) => (typeof raw[key] === 'string' ? (raw[key] as string) : '');
    const choice = text('choice');
    return {
      choice: choice === 'place' || choice === 'personal' || choice === 'change' ? choice : '',
      step: raw['step'] === 2 ? 2 : 1,
      title: text('title'), body: text('body'), district: text('district'), area: text('area'), department: text('department'),
    };
  } catch {
    return { ...EMPTY_DRAFT };
  }
}

/** Keep the draft; an untouched one is removed. */
export function writeDraft(draft: PetitionDraft): void {
  try {
    const untouched = !draft.choice && !draft.title && !draft.body && !draft.district && !draft.area && !draft.department;
    if (untouched) sessionStorage.removeItem(KEY);
    else sessionStorage.setItem(KEY, JSON.stringify(draft));
  } catch { /* the draft simply is not kept */ }
}

export function clearDraft(): void {
  writeDraft(EMPTY_DRAFT);
}

/** English i18n keys for the server's problem codes (§ quality checks). */
export const PROBLEM_TEXT: Readonly<Record<string, string>> = {
  title_short: 'The title is too short. Say what should change in at least 3 words.',
  title_long: 'The title is too long. Keep it within 160 characters.',
  body_short: 'The details are too short. Say what should change and why, in at least 12 words (5 if the title is clear and the place is specific).',
  body_long: 'The details are too long. Keep them within 5,000 characters.',
  body_repeats_title: 'The details only repeat the title. Say what should change and why.',
  place_required: 'Choose a district, or Statewide.',
  contact_details: 'Remove phone numbers, email addresses and ID numbers. Petitions are public.',
  all_caps: 'Please do not write the title in capital letters.',
  repeated_chars: 'A letter is repeated many times.',
  repeated_words: 'The details repeat the same words over and over.',
  mostly_symbols: 'Write this in words, not mostly symbols.',
  too_many_links: 'Use at most 2 links in the details.',
  duplicate: 'A petition with this title already exists for this place. Sign that one instead.',
};

/** The details are long enough to publish: the server's `body_short` rule. */
export const MIN_BODY_WORDS = 12;
export const MIN_BODY_LETTERS = 60;
/** The shorter minimum when the title is clear and the place is specific (`clearAsk` on the server). */
export const MIN_SHORT_BODY_WORDS = 5;
export const MIN_SHORT_BODY_LETTERS = 25;

/**
 * The minimum the details need for this draft. A title of 5 words and 25
 * letters, at a specific place (statewide, or a district with an area), needs
 * only a short reason; the server then suggests adding one.
 */
export function bodyMinimum(d: Pick<PetitionDraft, 'title' | 'district' | 'area'>): { minWords: number; minLetters: number } {
  const title = bodyCounts(d.title);
  const specific = d.district === 'statewide' || (/^\d+$/.test(d.district) && d.area.trim() !== '');
  return specific && title.words >= 5 && title.letters >= 25
    ? { minWords: MIN_SHORT_BODY_WORDS, minLetters: MIN_SHORT_BODY_LETTERS }
    : { minWords: MIN_BODY_WORDS, minLetters: MIN_BODY_LETTERS };
}

/** Words and letters as the server counts them: links aside, vowel signs not letters. */
export function bodyCounts(body: string): { words: number; letters: number } {
  const text = body.replace(/\b(?:https?:\/\/|www\.)\S+/giu, ' ');
  return {
    words: text.split(/\s+/).filter(Boolean).length,
    letters: text.match(/\p{L}/gu)?.length ?? 0,
  };
}
