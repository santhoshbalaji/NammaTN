import { Pipe, PipeTransform } from '@angular/core';

/**
 * Display helpers for source data that arrives in ALL CAPS (the TN Police
 * directory's unit and officer names, the Assembly roster's MLA names, some
 * AIS designations). The data is never changed — only how it is shown.
 *
 *   displayCase('SUPERINTENDENT OF POLICE')   → 'Superintendent of Police'
 *   displayCase('M.HARISH')                   → 'M.Harish'
 *   displayCase('APC AND PRINCIPAL SECRETARY') → 'APC and Principal Secretary'
 *   displayCase('Government of Tamil Nadu')   → unchanged (not shouting)
 *   displayCase('N4 PS') / ('HVF')            → unchanged (codes, no long word)
 *
 * In templates: `{{ name | displayCase }}`.
 */

/** Acronyms kept upper-case inside a title-cased string (vowel-bearing ones the
 *  no-vowel heuristic below would otherwise lower). */
const ACRONYMS = new Set([
  'ACS', 'ADGP', 'ADSP', 'AIS', 'APC', 'AWPS', 'AYUSH', 'CBCID', 'CEO', 'CHC', 'CID', 'CMDA', 'CSCID', 'CSGCID', 'EOW', 'IPREC', 'OCIU', 'PEW', 'SBCID', 'DGP', 'DIG', 'DSP', 'DVAC', 'ESI',
  'GOI', 'IAS', 'IFS', 'IGP', 'IPS', 'MLA', 'MP', 'NIB', 'PHC', 'SIPCOT', 'SIDCO', 'TANGEDCO', 'TANSI', 'TANTRANSCO',
  'TIDCO', 'TNPSC', 'TNUSRB', 'UHP', 'UPSC', 'USA', 'UK', 'EU',
]);
/** Joining words lower-cased mid-string. */
const SMALL = new Set(['a', 'an', 'and', 'as', 'at', 'by', 'for', 'in', 'of', 'on', 'or', 'the', 'to', 'via', 'with']);
const ROMAN = /^(?=[IVXL])[IVXL]{1,5}$/;
/** Name suffixes with their own spelling. */
const SUFFIX: Readonly<Record<string, string>> = { JR: 'Jr', SR: 'Sr' };

/** True when the text has Latin letters, none lower-case, and at least one word of 4+ letters. */
export function isShouting(text: string | null | undefined): boolean {
  if (!text) return false;
  if (/[a-z]/.test(text) || !/[A-Z]/.test(text)) return false;
  return /[A-Z]{4,}/.test(text);
}

function caseWord(word: string, first: boolean): string {
  if (!/[A-Z]/.test(word)) return word;
  if (SUFFIX[word]) return SUFFIX[word];
  if (ACRONYMS.has(word) || ROMAN.test(word) || /\d/.test(word)) return word;
  // Single letters are initials ("A P MAHABHARATHI"); vowel-less tokens are codes ("PS", "CCB", "TNPDCL").
  if (word.length === 1 || !/[AEIOUY]/.test(word)) return word;
  const lower = word.toLowerCase();
  if (!first && SMALL.has(lower)) return lower;
  return lower[0].toUpperCase() + lower.slice(1);
}

/** Title Case for ALL-CAPS source text; anything else is returned unchanged. */
export function displayCase(text: string | null | undefined): string {
  if (!text) return '';
  if (!isShouting(text)) return text;
  let first = true;
  // Words are runs of Latin letters/digits; punctuation (". - / ( ,") and
  // spaces separate them and are kept as-is ("M.HARISH" → "M.Harish").
  // An apostrophe inside a word stays in it ("FARMER'S" → "Farmer's").
  return text.replace(/[A-Za-z0-9]+(?:['’][A-Za-z]+)?/g, (w) => {
    const out = caseWord(w, first);
    first = false;
    return out;
  });
}

/** Case- and space-insensitive equality ("Chennai" vs "CHENNAI"). */
export function sameText(a: string | null | undefined, b: string | null | undefined): boolean {
  const norm = (s: string | null | undefined) => (s ?? '').trim().replace(/\s+/g, ' ').toLowerCase();
  return !!norm(a) && norm(a) === norm(b);
}

/**
 * The non-empty parts, display-cased, with case-insensitive duplicates
 * dropped (first one wins) — a meta line like "Chennai · CHENNAI" becomes
 * "Chennai".
 *
 *   distinctParts(['Pudukkottai', 'Pudukkottai', 'PUDUKKOTTAI'])  → ['Pudukkottai']
 */
export function distinctParts(parts: readonly (string | null | undefined)[]): string[] {
  const out: string[] = [];
  for (const p of parts) {
    const v = displayCase(p?.trim());
    if (v && !out.some((o) => sameText(o, v))) out.push(v);
  }
  return out;
}

/** `{{ value | displayCase }}` — see `displayCase`. */
@Pipe({ name: 'displayCase' })
export class DisplayCasePipe implements PipeTransform {
  transform(value: string | null | undefined): string {
    return displayCase(value);
  }
}

/**
 * Two-letter initials for a person card's media tile ("M. HARISH KUMAR" → "HK";
 * single-letter initials are skipped). Latin letters only; '?' when none.
 */
export function nameInitials(name: string | null | undefined): string {
  const parts = (name ?? '').replace(/[^A-Za-z\s]/g, ' ').split(/\s+/).filter((p) => p.length > 1);
  return (parts.length > 1 ? parts[0][0] + parts[1][0] : (parts[0] ?? '?').slice(0, 2)).toUpperCase();
}
