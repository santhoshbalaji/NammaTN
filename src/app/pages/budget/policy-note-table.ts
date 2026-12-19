/** Helpers for showing a Policy Note table exactly as printed. */

const NUMERIC = /^[-–−+(]?\s*(?:₹|Rs\.?)?\s*[\d,]+(?:\.\d+)?\s*%?\)?$/;

/** True for a cell that is a printed number ("1,234", "12.5", "(3)", "₹ 40", "–"). */
export function isNumericCell(v: string): boolean {
  const s = v.trim();
  return s === '' || s === '-' || s === '–' || s === '..' || NUMERIC.test(s);
}

/**
 * Columns to right-align: every non-empty cell is a printed number and at
 * least one is not blank. The first column (row labels) never is.
 */
export function numericColumns(rows: readonly (readonly string[])[], width: number): boolean[] {
  const out: boolean[] = [];
  for (let c = 0; c < width; c++) {
    if (c === 0) { out.push(false); continue; }
    let any = false;
    let all = true;
    for (const r of rows) {
      const v = (r[c] ?? '').trim();
      if (v && v !== '-' && v !== '–' && v !== '..') any = true;
      if (!isNumericCell(v)) { all = false; break; }
    }
    out.push(any && all);
  }
  return out;
}

/** "p. 55" / "pp. 55–56" for a PDF page range. */
export function pdfPages(from: number, to: number): string {
  return to && to > from ? `pp. ${from}–${to}` : `p. ${from}`;
}

/** The PDF URL opened at the table's first page. */
export function pdfPageUrl(url: string, page: number): string {
  return `${url.split('#')[0]}#page=${page}`;
}
