import { TestBed } from '@angular/core/testing';
import { PLAN_MAX, TripPlanService } from './trip-plan.service';

describe('TripPlanService', () => {
  let store: Map<string, string>;
  const fresh = () => {
    TestBed.resetTestingModule();
    return TestBed.inject(TripPlanService);
  };

  beforeEach(() => {
    store = new Map();
    vi.stubGlobal('localStorage', { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v) });
  });
  afterEach(() => vi.unstubAllGlobals());

  it('keeps the plan in order, without repeats, across visits', () => {
    const s = fresh();
    expect(s.add('a', 'b', 'a', 'c')).toBe(3);
    s.move('c', -1);
    s.move('a', -1);
    s.remove('b');
    expect(s.plan()).toEqual(['a', 'c']);
    expect(fresh().plan()).toEqual(['a', 'c']);
  });

  it('stops at the most a map route can hold', () => {
    const s = fresh();
    const many = Array.from({ length: PLAN_MAX + 3 }, (_, i) => `p${i}`);
    expect(s.add(...many)).toBe(PLAN_MAX);
    expect(s.full()).toBe(true);
    expect(s.add('late')).toBe(0);
  });

  it('remembers visited places and survives broken storage', () => {
    fresh().toggleBeen('a');
    expect(fresh().been().has('a')).toBe(true);
    fresh().toggleBeen('a');
    expect(fresh().been().has('a')).toBe(false);
    store.set('tn_visit_plan', '{broken');
    expect(fresh().plan()).toEqual([]);
  });
});
