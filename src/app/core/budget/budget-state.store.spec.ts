import { TestBed } from '@angular/core/testing';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { environment } from '../../../environments/environment';
import { BUDGET_LIVE_DELAY_MS, BudgetStateStore } from './budget-state.store';
import { BudgetService } from './budget.service';

/** Minimal EventSource stand-in: records every instance and whether it was closed. */
class FakeEventSource {
  static instances: FakeEventSource[] = [];
  onmessage: ((e: MessageEvent) => void) | null = null;
  closed = false;
  constructor(readonly url: string) { FakeEventSource.instances.push(this); }
  close(): void { this.closed = true; }
}

describe('BudgetStateStore live stream', () => {
  let store: BudgetStateStore;
  const overview = vi.fn(() => of(null as never));

  beforeEach(() => {
    vi.useFakeTimers();
    FakeEventSource.instances = [];
    vi.stubGlobal('EventSource', FakeEventSource);
    overview.mockClear();
    TestBed.configureTestingModule({
      providers: [{
        provide: BudgetService,
        useValue: { years: () => of(['2026-27']), overview, analysis: () => of(null) },
      }],
    });
    store = TestBed.inject(BudgetStateStore);
  });

  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it('opens the stream only after the first load has had time to settle', () => {
    store.init();
    expect(overview).toHaveBeenCalledTimes(1);
    expect(FakeEventSource.instances).toHaveLength(0);
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS);
    expect(FakeEventSource.instances).toHaveLength(1);
    expect(FakeEventSource.instances[0].url).toBe(`${environment.apiUrl}/budget/stream`);
  });

  it('reloads on a stream message', () => {
    store.init();
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS);
    FakeEventSource.instances[0].onmessage?.({} as MessageEvent);
    expect(overview).toHaveBeenCalledTimes(2);
  });

  it('is idempotent — repeated init() keeps one stream and one data load', () => {
    store.init();
    store.init();
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS);
    store.init();
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS);
    expect(FakeEventSource.instances).toHaveLength(1);
    expect(overview).toHaveBeenCalledTimes(1);
  });

  it('closes on disconnectLive() and reconnects on the next init()', () => {
    store.init();
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS);
    store.disconnectLive();
    expect(FakeEventSource.instances[0].closed).toBe(true);
    store.init();
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS);
    expect(FakeEventSource.instances).toHaveLength(2);
    expect(FakeEventSource.instances[1].closed).toBe(false);
  });

  it('cancels a pending open when the hub is left before the delay', () => {
    store.init();
    store.disconnectLive();
    vi.advanceTimersByTime(BUDGET_LIVE_DELAY_MS * 2);
    expect(FakeEventSource.instances).toHaveLength(0);
  });
});
