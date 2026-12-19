import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import type { Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, describe, expect, it } from 'vitest';
import type { Commitment, CommitmentEvidence } from '../../core/announcements/announcements.models';
import { countByStage, latestSteps } from '../../core/announcements/delivery-stages';
import { CommitmentsOverviewComponent, CommitmentsPledgesComponent } from './commitments-sections.component';

let eid = 0;
function ev(commitmentId: number, stage: CommitmentEvidence['stage'], date: string, coverage: 'full' | 'partial' = 'full'): CommitmentEvidence {
  return { id: ++eid, commitmentId, stage, date, coverage, summary: `${stage} on ${date}`, publisher: 'DIPR', url: 'https://cms.tn.gov.in/x.pdf' };
}

// Shaped like /announcements/commitments (furthest stage first).
const PLEDGES: Commitment[] = [
  { id: 14, departmentSlug: 'agriculture', departmentName: 'Agriculture', title: 'Full crop-loan waiver for small farmers', status: 'promised', kind: 'manifesto',
    stage: 'delivering', govVersion: 'Waived in full up to ₹75,000.', govVersionUrl: 'https://cms.tn.gov.in/go70.pdf',
    evidence: [ev(14, 'announced', '2026-05-25'), ev(14, 'ordered', '2026-06-19'), ev(14, 'delivering', '2026-09-08')] },
  { id: 13, departmentSlug: 'health', departmentName: 'Health', title: 'Free annual health check-ups and hospital modernisation', status: 'promised', kind: 'manifesto',
    stage: 'launched', stagePartial: true, evidence: [ev(13, 'announced', '2026-08-17', 'partial'), ev(13, 'launched', '2026-11-18', 'partial')] },
  { id: 20, departmentSlug: 'cooperation-food', departmentName: 'Co-operation', title: 'Six free LPG cylinders a year', status: 'promised', kind: 'manifesto',
    stage: 'announced', stagePartial: true, govVersion: 'Phase 1 refunds 3 cylinders a year.', evidence: [ev(20, 'announced', '2026-08-24', 'partial')] },
  { id: 4, departmentSlug: 'social-welfare', departmentName: 'Social Welfare', title: '₹15,000 a year for mothers of schoolgirls', status: 'promised', kind: 'manifesto',
    stage: 'pledged', evidence: [] },
];

describe('delivery stages', () => {
  it('counts every stage and lists the newest steps first', () => {
    expect(countByStage(PLEDGES)).toEqual({ pledged: 1, announced: 1, funded: 0, ordered: 0, launched: 1, delivering: 1 });
    const steps = latestSteps(PLEDGES, 3);
    expect(steps.map((s) => s.e.date)).toEqual(['2026-11-18', '2026-09-08', '2026-08-24']);
  });
});

describe('commitment sections', () => {
  afterEach(() => TestBed.resetTestingModule());

  function render<T>(cmp: Type<T>, inputs: Record<string, unknown>) {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(cmp);
    for (const [k, v] of Object.entries(inputs)) f.componentRef.setInput(k, v);
    f.detectChanges();
    return f;
  }

  it('overview shows stages without any grade, the latest steps and where the government differs', () => {
    const f = render(CommitmentsOverviewComponent, { commitments: PLEDGES, year: '2026-27', budgetCount: 126, provisionCount: 84, schemeCount: 35 });
    const el = f.nativeElement as HTMLElement;
    const text = el.textContent ?? '';
    expect(text).toContain('Where the 4 pledges stand');
    expect(el.querySelector('.cm-big strong')?.textContent).toBe('3');
    expect(text).toContain('This is not a score');
    expect(text).not.toMatch(/\bgrade\b/i);
    expect(el.querySelectorAll('.cm-stackbar span').length).toBe(6);
    expect(el.querySelector('.cm-feed li b')?.textContent).toContain('Free annual health check-ups');
    const diffs = [...el.querySelectorAll('.cm-diffs li')];
    expect(diffs.length).toBe(2);
    expect(diffs[0].textContent).toContain('₹75,000');

    let picked = '';
    f.componentInstance.openStage.subscribe((s: string) => (picked = s));
    (el.querySelectorAll('.cm-legend-btn')[5] as HTMLButtonElement).click();
    expect(picked).toBe('delivering');
  });

  it('pledges filter by stage and department and show partial cover, the official version and the timeline', () => {
    const f = render(CommitmentsPledgesComponent, { commitments: PLEDGES });
    let el = f.nativeElement as HTMLElement;
    expect(el.querySelectorAll('.cm-plist > li').length).toBe(4);
    expect(el.textContent).toContain('Covers part of the pledge');
    expect(el.textContent).toContain("Government's version");
    expect(el.textContent).toContain('All 3 official steps');
    expect(el.textContent).toContain('No official step found yet');

    f.componentRef.setInput('stage', 'announced');
    f.detectChanges();
    el = f.nativeElement as HTMLElement;
    expect(el.querySelectorAll('.cm-plist > li').length).toBe(1);
    expect(el.textContent).toContain('Six free LPG cylinders');

    f.componentRef.setInput('stage', '');
    f.componentRef.setInput('department', 'agriculture');
    f.detectChanges();
    expect((f.nativeElement as HTMLElement).querySelectorAll('.cm-plist > li').length).toBe(1);
  });
});
