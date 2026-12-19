import { describe, it, expect } from 'vitest';
import {
  DISPLAY_STATUS_META,
  DisplayStatus,
  displayStatusMeta,
  severityMeta,
} from './issue.models';

/**
 * The status→badge mapping is the heart of the citizen tracking loop — every
 * place a report's state is shown derives its label + colour from here. These
 * tests pin the mapping (and its fallbacks) so a regression can't silently
 * mislabel a report's status or strip its colour.
 */
describe('displayStatusMeta — issue status → badge label/colour', () => {
  const cases: { status: DisplayStatus; label: string }[] = [
    { status: 'unverified', label: 'Unverified' },
    { status: 'verified', label: 'Verified' },
    { status: 'disputed', label: 'Disputed' },
    { status: 'fix_pending', label: 'Fix reported' },
    { status: 'resolved', label: 'Resolved' },
    { status: 'fix_disputed', label: 'Fix disputed' },
  ];

  it('maps every known display status to its label', () => {
    for (const c of cases) {
      expect(displayStatusMeta(c.status).label).toBe(c.label);
    }
  });

  it('returns a design-token colour (var(--…)) for every known status', () => {
    for (const c of cases) {
      expect(displayStatusMeta(c.status).color).toMatch(/^var\(--[a-z-]+\)$/);
    }
  });

  it('covers exactly the six DisplayStatus values — no orphans', () => {
    expect(Object.keys(DISPLAY_STATUS_META).sort()).toEqual(cases.map((c) => c.status).sort());
  });

  it('falls back to the raw status as label + a muted colour for unknown values', () => {
    const meta = displayStatusMeta('totally_unknown_status');
    expect(meta.label).toBe('totally_unknown_status');
    expect(meta.color).toBe('var(--text-muted)');
  });

  it('does not map any status colour onto a brand token (status hues stay functional)', () => {
    for (const v of Object.values(DISPLAY_STATUS_META)) {
      expect(v.color).not.toMatch(/--brand/);
    }
  });
});

describe('severityMeta — issue severity → label/colour', () => {
  it('maps the four severities to labels', () => {
    expect(severityMeta('low').label).toBe('Low');
    expect(severityMeta('medium').label).toBe('Medium');
    expect(severityMeta('high').label).toBe('High');
    expect(severityMeta('critical').label).toBe('Critical');
  });

  it('falls back to the raw value + muted colour for unknown severities', () => {
    const meta = severityMeta('nuclear');
    expect(meta.label).toBe('nuclear');
    expect(meta.color).toBe('var(--text-muted)');
  });
});
