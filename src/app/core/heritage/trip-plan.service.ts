import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';

const PLAN_KEY = 'tn_visit_plan';
const BEEN_KEY = 'tn_visit_been';

/** Google Maps takes one destination and nine stops on the way. */
export const PLAN_MAX = 10;

/**
 * The reader's own trip (places in visiting order) and the places they have
 * been to. Both stay on this device; nothing is sent to the server.
 */
@Injectable({ providedIn: 'root' })
export class TripPlanService {
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly planned = signal<readonly string[]>(this.read(PLAN_KEY).slice(0, PLAN_MAX));
  private readonly visited = signal<ReadonlySet<string>>(new Set(this.read(BEEN_KEY)));

  /** Slugs of the planned places, in visiting order. */
  readonly plan = this.planned.asReadonly();
  readonly been = this.visited.asReadonly();
  readonly full = computed(() => this.planned().length >= PLAN_MAX);

  set(slugs: readonly string[]): void {
    this.planned.set([...new Set(slugs)].slice(0, PLAN_MAX));
    this.write(PLAN_KEY, this.planned());
  }

  /** Adds places at the end and returns how many fitted. */
  add(...slugs: string[]): number {
    const before = this.planned().length;
    this.set([...this.planned(), ...slugs]);
    return this.planned().length - before;
  }

  remove(slug: string): void {
    this.set(this.planned().filter((s) => s !== slug));
  }

  /** Moves a place one step earlier (-1) or later (1). */
  move(slug: string, step: -1 | 1): void {
    const list = [...this.planned()];
    const from = list.indexOf(slug);
    const to = from + step;
    if (from < 0 || to < 0 || to >= list.length) return;
    [list[from], list[to]] = [list[to], list[from]];
    this.set(list);
  }

  toggleBeen(slug: string): void {
    const next = new Set(this.visited());
    if (!next.delete(slug)) next.add(slug);
    this.visited.set(next);
    this.write(BEEN_KEY, [...next]);
  }

  private read(key: string): string[] {
    if (!this.isBrowser) return [];
    try {
      const v: unknown = JSON.parse(localStorage.getItem(key) ?? '[]');
      return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
    } catch {
      return [];
    }
  }

  private write(key: string, value: readonly string[]): void {
    if (!this.isBrowser) return;
    try {
      localStorage.setItem(key, JSON.stringify(value));
    } catch {
      /* storage is full or blocked: the plan lasts for this visit only */
    }
  }
}
