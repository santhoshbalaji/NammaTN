/** Text rules shared by the two "Post on X" composers (reports and petitions). */

export const X_LIMIT = 280;
/** X counts every link as this many characters. */
export const X_LINK_WEIGHT = 23;

/** X's weighted length (code points above U+10FF, e.g. emoji, count double; links count 23). */
export function xWeightedLength(text: string): number {
  let n = 0;
  for (const ch of text.normalize('NFC')) {
    const c = ch.codePointAt(0) ?? 0;
    n += c <= 0x10ff || (c >= 0x2000 && c <= 0x200d) || (c >= 0x2010 && c <= 0x201f) || (c >= 0x2032 && c <= 0x2037) ? 1 : 2;
  }
  return n;
}

/** Insert @handle right after the last existing tag (or at the end). */
export function insertMention(text: string, handle: string, existing: string[]): string {
  let pos = -1;
  for (const e of existing) {
    const m = new RegExp('@' + e + '(?![A-Za-z0-9_])', 'i').exec(text);
    if (m) pos = Math.max(pos, m.index + m[0].length);
  }
  const tok = '@' + handle;
  return pos >= 0 ? text.slice(0, pos) + ' ' + tok + text.slice(pos) : `${text.trimEnd()} ${tok}`;
}

/** Take @handle out of a post, with the space before it. */
export function removeMention(text: string, handle: string): string {
  return text.replace(new RegExp('\\s*@' + handle + '(?![A-Za-z0-9_])', 'i'), '');
}

/** English i18n keys for the kind of office an account belongs to. */
export const X_ROLE_LABELS: Record<string, string> = {
  institution: 'Responsible office',
  district: 'District administration',
  mla: 'MLA',
  minister: 'Minister',
  chief_minister: 'Chief Minister',
  cm_office: "CM's Office",
};
