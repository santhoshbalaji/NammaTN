import { describe, expect, it } from 'vitest';
import { PublicAssemblyRow, PublicMinisterRow } from '../public-dashboards/public-dashboard.models';
import { findIssueAssembly, findIssuePortfolioMinisters } from './issue-accountability';

const counts = { total: 0, open: 0, verified: 0, fixPending: 0, resolved: 0, disputed: 0 };

const assemblies: PublicAssemblyRow[] = [
  { id: 27, acNumber: 27, slug: 'sholinganallur', name: 'Sholinganallur', publicIssues: counts },
  { id: 28, acNumber: 28, slug: 'alandur', name: 'Alandur', publicIssues: counts },
];

function minister(slug: string, departments: string[]): PublicMinisterRow {
  return {
    id: slug.length,
    slug,
    name: slug,
    position: 'Minister',
    ministry: departments.join(', '),
    departments: departments.map((department) => ({
      slug: department,
      name: department,
      publicIssues: counts,
    })),
    publicIssues: counts,
  };
}

describe('issue public-accountability joins', () => {
  it('links an issue to its canonical Assembly record by id', () => {
    expect(findIssueAssembly(assemblies, 27)?.slug).toBe('sholinganallur');
  });

  it('does not guess an Assembly route when no canonical record matches', () => {
    expect(findIssueAssembly(assemblies, 999)).toBeNull();
    expect(findIssueAssembly(assemblies, undefined)).toBeNull();
  });

  it('returns every Minister whose published portfolio contains the department', () => {
    const ministers = [
      minister('first-minister', ['municipal-admin']),
      minister('second-minister', ['municipal-admin', 'water-resources']),
      minister('unrelated-minister', ['highways']),
    ];

    expect(findIssuePortfolioMinisters(ministers, 'municipal-admin').map((row) => row.slug)).toEqual([
      'first-minister',
      'second-minister',
    ]);
  });

  it('matches canonical slugs defensively and returns no inferred fallback', () => {
    const ministers = [minister('water-minister', ['water-resources'])];
    expect(findIssuePortfolioMinisters(ministers, ' WATER-RESOURCES ')).toHaveLength(1);
    expect(findIssuePortfolioMinisters(ministers, 'unknown')).toEqual([]);
    expect(findIssuePortfolioMinisters(ministers, undefined)).toEqual([]);
  });
});
