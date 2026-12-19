import { TestBed } from '@angular/core/testing';
import { Observable, of, throwError } from 'rxjs';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BudgetStateStore } from '../../core/budget/budget-state.store';
import { DepartmentBudget, DepartmentRowSaveInput } from '../../core/budget/budget.models';
import { BudgetService } from '../../core/budget/budget.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { deptSaveRequest, FinancePortalDepartmentsComponent, planDeptSave } from './finance-portal-departments.component';

const dept = {
  departmentSlug: 'health',
  departmentName: 'Health',
  demandNo: 19,
  allocatedRevenue: 100,
  allocatedCapital: 20,
  revisedEstimate: 130,
  spentToDate: 50,
  openingDebt: 7,
  actualsSourceUrl: 'https://finance.tn.gov.in/x.pdf',
  asOfDate: '2026-09-01',
} as unknown as DepartmentBudget;

/** The editor row exactly as makeDeptRow builds it for `dept`. */
const row = (over: Partial<Record<string, string>> = {}) => ({
  dept,
  demandNo: '19',
  allocatedRevenue: '100',
  allocatedCapital: '20',
  revisedEstimate: '130',
  spentToDate: '50',
  openingDebt: '7',
  sourceUrl: 'https://finance.tn.gov.in/x.pdf',
  asOf: '2026-09',
  ...over,
});

describe('planDeptSave', () => {
  it('writes nothing when nothing changed', () => {
    expect(planDeptSave(row())).toEqual({});
  });

  it('sends only the allocation when only the allocation changed', () => {
    const p = planDeptSave(row({ allocatedCapital: '25' }));
    expect(p.allocation).toEqual({ demandNo: 19, allocatedRevenue: 100, allocatedCapital: 25 });
    expect(p.actuals).toBeUndefined();
    expect(p.openingDebt).toBeUndefined();
  });

  it('sends the actuals with the source and month shown when the spend changed', () => {
    const p = planDeptSave(row({ spentToDate: '60' }));
    expect(p.allocation).toBeUndefined();
    expect(p.actuals).toEqual({
      revisedEstimate: 130, spentToDate: 60,
      sourceUrl: 'https://finance.tn.gov.in/x.pdf', asOfDate: '2026-09',
    });
  });

  it('sends the actuals when only the source changed, and a cleared source as empty', () => {
    expect(planDeptSave(row({ sourceUrl: '' })).actuals?.sourceUrl).toBe('');
    expect(planDeptSave(row({ asOf: '2026-10' })).actuals?.asOfDate).toBe('2026-10');
  });

  it('never re-sends the opening debt unless it changed', () => {
    expect(planDeptSave(row({ spentToDate: '60' })).openingDebt).toBeUndefined();
    expect(planDeptSave(row({ openingDebt: '9' })).openingDebt).toBe(9);
  });

  it('rejects negative values, a non-http source and a bad month', () => {
    expect(planDeptSave(row({ spentToDate: '-1' })).error).toBe('Values must be non-negative.');
    expect(planDeptSave(row({ sourceUrl: 'javascript:alert(1)' })).error).toBe('The source must be a full http(s) link.');
    expect(planDeptSave(row({ asOf: '2026-13' })).error).toBe('The as-of month must be YYYY-MM.');
  });
});

describe('deptSaveRequest', () => {
  it('is null when nothing changed or the plan is invalid', () => {
    expect(deptSaveRequest(planDeptSave(row()))).toBeNull();
    expect(deptSaveRequest(planDeptSave(row({ spentToDate: '-1' })))).toBeNull();
  });

  it('puts every changed part in one body, and only those', () => {
    expect(deptSaveRequest(planDeptSave(row({ allocatedCapital: '25', spentToDate: '60', openingDebt: '9' })))).toEqual({
      allocation: { demandNo: 19, allocatedRevenue: 100, allocatedCapital: 25 },
      actuals: { revisedEstimate: 130, spentToDate: 60, sourceUrl: 'https://finance.tn.gov.in/x.pdf', asOfDate: '2026-09' },
      openingDebt: 9,
    });
    expect(deptSaveRequest(planDeptSave(row({ openingDebt: '0' })))).toEqual({ openingDebt: 0 });
  });
});

describe('FinancePortalDepartmentsComponent.saveRow', () => {
  afterEach(() => TestBed.resetTestingModule());

  const setup = (reply: () => Observable<DepartmentBudget>) => {
    const save = vi.fn((_slug: string, _body: DepartmentRowSaveInput, _year?: string) => reply());
    const load = vi.fn();
    TestBed.configureTestingModule({
      providers: [
        { provide: BudgetService, useValue: { financeSaveDepartmentRow: save } },
        { provide: BudgetStateStore, useValue: { selectedYear: () => '2026-27', load } },
        { provide: I18nService, useValue: { t: (k: string) => k } },
      ],
    });
    const cmp = TestBed.runInInjectionContext(() => new FinancePortalDepartmentsComponent());
    const r = { ...row({ allocatedCapital: '25', openingDebt: '9' }), editing: true, saving: false, saved: false, error: '' };
    return { cmp, r, save, load };
  };

  it('sends one request with every changed part and leaves edit mode on success', () => {
    const { cmp, r, save, load } = setup(() => of({ ...dept, allocatedCapital: 25, openingDebt: 9 } as DepartmentBudget));
    cmp.saveRow(r);
    expect(save).toHaveBeenCalledTimes(1);
    expect(save).toHaveBeenCalledWith('health', {
      allocation: { demandNo: 19, allocatedRevenue: 100, allocatedCapital: 25 },
      openingDebt: 9,
    }, '2026-27');
    expect(r).toMatchObject({ editing: false, saving: false, saved: true, allocatedCapital: '25', openingDebt: '9' });
    expect(load).toHaveBeenCalled();
  });

  it('on an error keeps the row in edit mode with the edits and the message', () => {
    const { cmp, r, save, load } = setup(() => throwError(() => ({ error: { error: 'could not save department budget; nothing was changed' } })));
    cmp.saveRow(r);
    expect(save).toHaveBeenCalledTimes(1);
    expect(r).toMatchObject({
      editing: true, saving: false, saved: false, allocatedCapital: '25', openingDebt: '9',
      error: 'could not save department budget; nothing was changed',
    });
    expect(r.dept).toBe(dept);
    expect(load).not.toHaveBeenCalled();
  });

  it('sends nothing when nothing changed', () => {
    const { cmp, save } = setup(() => of(dept));
    const r = { ...row(), editing: true, saving: false, saved: false, error: '' };
    cmp.saveRow(r);
    expect(save).not.toHaveBeenCalled();
    expect(r.editing).toBe(false);
  });
});
