import { describe, expect, it } from 'vitest';
import { BudgetDemand } from '../../core/budget/budget-transparency.models';
import { demandScope, demandScopeLabel, filterBudgetDemands } from './budget-revisions.component';

const demand = (demandNo: number, demandTitle: string, departmentName: string, allocationScope: string, keyContent = ''): BudgetDemand => ({
  fiscalYear: '2026-27', version: 'RBE', demandNo, demandTitle, parentGroup: '', departmentSlug: '', departmentName,
  allocationScope, scopeNote: '', keyContent, nammatnModuleCoverage: '', dataCompletenessStatus: '', coverageStatus: '',
  recommendedContent: '', sourcePublication: '', sourceUrl: '',
});

const demands = [
  demand(1, 'STATE LEGISLATURE', 'Legislative Assembly Secretariat', 'unallocated'),
  demand(6, 'ANIMAL HUSBANDRY', 'Animal Husbandry, Dairying and Fisheries', 'combined', 'veterinary polyclinics'),
  demand(7, 'FISHERIES AND FISHERMEN WELFARE', 'Animal Husbandry, Dairying and Fisheries', 'combined'),
  demand(14, 'ENERGY DEPARTMENT', 'Energy Department', 'standalone', '200 free units; rooftop solar'),
];

describe('budget revisions — demand list', () => {
  it('buckets scopes, unknown values counting as standalone (as before)', () => {
    expect(demandScope({ allocationScope: 'combined' })).toBe('combined');
    expect(demandScope({ allocationScope: 'unallocated' })).toBe('unallocated');
    expect(demandScope({ allocationScope: 'something-new' })).toBe('standalone');
    expect(demandScopeLabel('combined')).toBe('combined parent total');
    expect(demandScopeLabel('unallocated')).toBe('allocation not stated');
    expect(demandScopeLabel('standalone')).toBe('standalone RBE');
  });

  it('searches number, title, department and content — every word, any case', () => {
    expect(filterBudgetDemands(demands, 'solar', '').map((d) => d.demandNo)).toEqual([14]);
    expect(filterBudgetDemands(demands, 'animal fisheries', '').map((d) => d.demandNo)).toEqual([6, 7]);
    expect(filterBudgetDemands(demands, '14', '').map((d) => d.demandNo)).toEqual([14]);
    expect(filterBudgetDemands(demands, '', '')).toHaveLength(4);
  });

  it('combines search with the scope filter over the whole list', () => {
    expect(filterBudgetDemands(demands, '', 'combined').map((d) => d.demandNo)).toEqual([6, 7]);
    expect(filterBudgetDemands(demands, 'veterinary', 'combined').map((d) => d.demandNo)).toEqual([6]);
    expect(filterBudgetDemands(demands, 'energy', 'combined')).toEqual([]);
  });
});
