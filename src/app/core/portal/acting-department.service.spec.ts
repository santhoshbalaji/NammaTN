import { TestBed } from '@angular/core/testing';
import { describe, it, expect, beforeEach } from 'vitest';

import { ActingDepartmentService } from './acting-department.service';

describe('ActingDepartmentService', () => {
  let service: ActingDepartmentService;

  beforeEach(() => {
    TestBed.configureTestingModule({ providers: [ActingDepartmentService] });
    service = TestBed.inject(ActingDepartmentService);
  });

  it('starts unset', () => {
    expect(service.slug()).toBeNull();
  });

  it('set() stores a trimmed slug', () => {
    service.set('  public-works  ');
    expect(service.slug()).toBe('public-works');
  });

  it('set(null) / set("") clears the slug', () => {
    service.set('public-works');
    service.set(null);
    expect(service.slug()).toBeNull();

    service.set('public-works');
    service.set('');
    expect(service.slug()).toBeNull();
  });

  it('clear() resets the slug', () => {
    service.set('public-works');
    service.clear();
    expect(service.slug()).toBeNull();
  });
});
