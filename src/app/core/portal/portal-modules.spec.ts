import { describe, it, expect } from 'vitest';

import {
  resolvePortalForDepartment,
  specializedPortalFor,
} from './portal-modules';

/**
 * portal-modules resolver: the single source of truth for "which portal does
 * this department land in" — specialized departments (Health/Police/Finance)
 * go to their own portal; every other department falls through to the
 * generic Department Portal with `?department=<slug>`.
 */
describe('resolvePortalForDepartment', () => {
  it('resolves the Health department to /health-portal', () => {
    expect(resolvePortalForDepartment('health')).toEqual({
      route: '/health-portal',
      specialized: true,
    });
  });

  it('resolves the Finance department to /finance-portal', () => {
    expect(resolvePortalForDepartment('finance')).toEqual({
      route: '/finance-portal',
      specialized: true,
    });
  });

  it('resolves the Home department (which houses Police) to /police-portal', () => {
    expect(resolvePortalForDepartment('home')).toEqual({
      route: '/police-portal',
      specialized: true,
    });
  });

  it('resolves the Energy department to /energy-portal', () => {
    expect(resolvePortalForDepartment('energy')).toEqual({
      route: '/energy-portal',
      specialized: true,
    });
  });

  it('resolves an arbitrary generic department to /department-portal with a department query param', () => {
    expect(resolvePortalForDepartment('public-works')).toEqual({
      route: '/department-portal',
      queryParams: { department: 'public-works' },
      specialized: false,
    });
  });

  it('resolves another real generic department the same way', () => {
    expect(resolvePortalForDepartment('natural-resources')).toEqual({
      route: '/department-portal',
      queryParams: { department: 'natural-resources' },
      specialized: false,
    });
  });

  it('is case-safe, since departments.slug values are always lowercase', () => {
    expect(resolvePortalForDepartment('HEALTH')).toEqual({
      route: '/health-portal',
      specialized: true,
    });
    expect(resolvePortalForDepartment('Public-Works')).toEqual({
      route: '/department-portal',
      queryParams: { department: 'public-works' },
      specialized: false,
    });
  });
});

describe('specializedPortalFor', () => {
  it('returns the matching PortalModuleDef for a specialized department slug', () => {
    expect(specializedPortalFor('police' /* not a real slug */)).toBeNull();
    expect(specializedPortalFor('home')?.key).toBe('police');
    expect(specializedPortalFor('health')?.key).toBe('health');
    expect(specializedPortalFor('finance')?.key).toBe('finance');
    expect(specializedPortalFor('energy')?.key).toBe('energy');
  });

  it('returns null for a generic department slug', () => {
    expect(specializedPortalFor('public-works')).toBeNull();
  });
});
