import { describe, expect, it } from 'vitest';
import type { AuditFinding } from '../../core/api/generated/models';
import { filterByKind, findingSources, kindCounts, reportNumberParts } from './audit-findings.component';

const finding = (reportId: string, reportNumber: string, page: number): AuditFinding => ({
  reportId, reportNumber, reportTitle: '', reportType: '', tabledDate: '2025-04-29', kind: 'paragraph', para: '3.1.1', title: 't', section: '', chapter: '', department: 'D', refParas: [], refPageUrl: '',
  pdfPage: page, pageUrl: `https://cag.gov.in/r/${reportId}.pdf#page=${page}`, summary: 's', amountsCr: [], scanned: false,
});

describe('CAG audit findings', () => {
  it('splits a report number into number and year', () => {
    expect(reportNumberParts('1/2025')).toEqual({ no: '1', year: '2025' });
    expect(reportNumberParts('')).toEqual({ no: '', year: '' });
  });

  it('lists each report once, linking the whole PDF', () => {
    const src = findingSources(
      [finding('121536', '1/2025', 87), finding('121536', '1/2025', 92), finding('121017', '1/2024', 107)],
      (no, year) => `Report ${no} of ${year}`,
    );
    expect(src).toEqual([
      { label: 'Report 1 of 2025', href: 'https://cag.gov.in/r/121536.pdf' },
      { label: 'Report 1 of 2024', href: 'https://cag.gov.in/r/121017.pdf' },
    ]);
  });

  it('counts the kinds, leaves out empty ones and filters', () => {
    const rec = { ...finding('122036', '2/2025', 96), kind: 'recommendation' };
    const all = [finding('121536', '1/2025', 87), rec, { ...rec, pdfPage: 97 }];
    expect(kindCounts(all)).toEqual([{ kind: 'paragraph', count: 1 }, { kind: 'recommendation', count: 2 }]);
    expect(filterByKind(all, 'recommendation')).toHaveLength(2);
    expect(filterByKind(all, 'conclusion')).toHaveLength(0);
    expect(filterByKind(all, 'all')).toHaveLength(3);
  });
});
