import { describe, expect, it } from 'vitest';
import { isNumericCell, numericColumns, pdfPages, pdfPageUrl } from './policy-note-table';

describe('policy note table helpers', () => {
  it('recognises printed numbers', () => {
    for (const v of ['1,234', '12.5', '(3)', '₹ 40', 'Rs. 1,200.50', '45%', '–', '', '-1,000']) expect(isNumericCell(v)).toBe(true);
    for (const v of ['Ariyalur', '2025-26', 'Nos.', '12 units']) expect(isNumericCell(v)).toBe(false);
  });

  it('right-aligns only all-number columns, never the label column', () => {
    const rows = [['Ariyalur', '3', 'Yes', ''], ['Total', '1,203', 'No', '–']];
    expect(numericColumns(rows, 4)).toEqual([false, true, false, false]);
    expect(numericColumns([['12', '3']], 2)).toEqual([false, true]);
  });

  it('formats page references and links', () => {
    expect(pdfPages(55, 55)).toBe('p. 55');
    expect(pdfPages(55, 0)).toBe('p. 55');
    expect(pdfPages(55, 57)).toBe('pp. 55–57');
    expect(pdfPageUrl('https://cms.tn.gov.in/x.pdf', 55)).toBe('https://cms.tn.gov.in/x.pdf#page=55');
    expect(pdfPageUrl('https://cms.tn.gov.in/x.pdf#page=2', 9)).toBe('https://cms.tn.gov.in/x.pdf#page=9');
  });
});
