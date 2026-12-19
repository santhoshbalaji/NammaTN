import { describe, expect, it } from 'vitest';
import { budgetAsyncState, formatCrore, gsdpShare, signedCrore } from './budget-format';
import { hasLinkedActuals } from './budget-departments.component';
import { announcementStatusLabel, districtScopeNames } from './budget-local.component';

const store = (loading: boolean, error: string, overview: unknown) => ({ loading: () => loading, error: () => error, overview: () => overview });

describe('budget format helpers', () => {
  it('maps the store to a ui-async state (error only when nothing can be shown)', () => {
    expect(budgetAsyncState(store(true, '', null))).toBe('loading');
    expect(budgetAsyncState(store(false, '', {}))).toBe('ready');
    expect(budgetAsyncState(store(false, 'boom', {}))).toBe('ready');
    expect(budgetAsyncState(store(false, 'boom', null))).toBe('error');
    expect(budgetAsyncState(store(false, '', null))).toBe('empty');
  });

  it('formats crore amounts, lakh-crore above ₹1 L cr', () => {
    expect(formatCrore(null)).toBe('—');
    expect(formatCrore(undefined, 'Not stated')).toBe('Not stated');
    expect(formatCrore(2486)).toBe('₹2,486 cr');
    expect(formatCrore(109900)).toBe('₹1.10 L cr');
    expect(signedCrore(131)).toBe('+₹131 cr');
    expect(signedCrore(0)).toBe('+₹0 cr');
  });

  it('expresses a figure as a share of GSDP with a translated suffix', () => {
    expect(gsdpShare(109900, 406700, 'of GSDP')).toBe('27.0% of GSDP');
    expect(gsdpShare(-55775, 406700, 'of GSDP')).toBe('13.7% of GSDP');
    expect(gsdpShare(0, 406700, 'x')).toBe('');
    expect(gsdpShare(10, 0, 'x')).toBe('');
  });

  it('shows department actuals only when source-linked or mixed', () => {
    expect(hasLinkedActuals({ actualsEvidenceStatus: 'source_linked' })).toBe(true);
    expect(hasLinkedActuals({ actualsEvidenceStatus: 'mixed' })).toBe(true);
    expect(hasLinkedActuals({ actualsEvidenceStatus: 'evidence_missing' })).toBe(false);
    expect(hasLinkedActuals({ actualsEvidenceStatus: 'not_reported' })).toBe(false);
  });

  it('labels district announcements', () => {
    expect(announcementStatusLabel('initial_allocation')).toBe('Initial allocation');
    expect(announcementStatusLabel('budgeted')).toBe('Budgeted');
    expect(announcementStatusLabel('anything')).toBe('Announced');
    expect(districtScopeNames(['chennai'], (n) => `+${n} more`)).toBe('Chennai');
    expect(districtScopeNames(['the-nilgiris', 'salem', 'erode', 'karur', 'theni'], (n) => `+${n} more`)).toBe('The Nilgiris, Salem, Erode +2 more');
  });
});
