import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { FilterChipsComponent, type FilterChipOption } from './filter-chips.component';
import { FilterTagComponent } from './filter-tag.component';
import { ListCardComponent } from './list-card.component';
import { NoticeComponent } from './notice.component';
import { PagerComponent } from './pager.component';
import { StatTileComponent } from './stat-tile.component';

// Step 2 (/issues onto spartan): the controlled modes, the applied-filter tag,
// the keyset pager and the boxed notice.

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([])] }));
afterEach(() => TestBed.resetTestingModule());

/** The /issues semantics: clicking the active status tile clears back to "Total" (''),
 *  and clicking "Total" while it is active keeps it active. */
@Component({
  imports: [StatTileComponent, FilterChipsComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-stat-tile id="total" selectable controlled [value]="10" label="Total" [selected]="status() === ''" (press)="set('')" />
    <ui-stat-tile id="fix" selectable controlled [value]="2" label="Fix reported" tone="fix" [icon]="null"
      [selected]="status() === 'fix'" (press)="set('fix')" />
    <ui-filter-chips id="cats" controlled [options]="opts" [value]="category() || 'all'"
      (picked)="pick($event)" />
  `,
})
class ControlledHost {
  readonly status = signal('');
  readonly category = signal('');
  presses = 0;
  readonly opts: FilterChipOption[] = [
    { value: 'all', label: 'All', count: 3 },
    { value: 'roads', label: 'Roads', count: 2 },
  ];
  set(s: string): void {
    this.presses++;
    this.status.set(this.status() === s ? '' : s);
  }
  pick(v: string): void {
    const slug = v === 'all' ? '' : v;
    this.category.set(this.category() === slug ? '' : slug);
  }
}

@Component({
  imports: [FilterTagComponent, PagerComponent, NoticeComponent, ListCardComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-filter-tag id="rm" [icon]="null" (remove)="removed = removed + 1">Chennai</ui-filter-tag>
    <ui-filter-tag id="lock" tone="locked"><strong>Perambur</strong></ui-filter-tag>
    <ui-filter-tag id="jump" tone="link" [link]="['/issues', 42]">Open report #42</ui-filter-tag>
    <ui-pager id="pg" [page]="page()" [hasMore]="more()" [lastPage]="last()" [pageSize]="25"
      (first)="log.push('first')" (prev)="log.push('prev')" (next)="log.push('next')" (last)="log.push('last')"
      (pageSizeChange)="log.push('size:' + $event)" />
    <ui-notice id="box" tone="warn" boxed>Anonymous</ui-notice>
    <ui-list-card id="lc" title="T" [link]="['/issues', 1]" asideWide><span aside>Verify</span></ui-list-card>
  `,
})
class PartsHost {
  removed = 0;
  readonly page = signal(1);
  readonly more = signal(true);
  readonly last = signal<number | null>(null);
  readonly log: string[] = [];
}

describe('controlled ui-stat-tile / ui-filter-chips', () => {
  it('stat tile never flips itself; the host decides via [selected]', async () => {
    const f = TestBed.createComponent(ControlledHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const total = el.querySelector('#total button') as HTMLButtonElement;
    const fix = el.querySelector('#fix button') as HTMLButtonElement;
    expect(total.getAttribute('aria-pressed')).toBe('true');
    expect(el.querySelector('#fix .ui-st-num')?.getAttribute('data-tone')).toBe('fix');

    // Clicking the active "Total" tile keeps it active (one press, no flip).
    total.click();
    await settle(f);
    expect(f.componentInstance.presses).toBe(1);
    expect(total.getAttribute('aria-pressed')).toBe('true');

    fix.click();
    await settle(f);
    expect(f.componentInstance.status()).toBe('fix');
    expect(fix.getAttribute('aria-pressed')).toBe('true');
    expect(total.getAttribute('aria-pressed')).toBe('false');

    // Clicking the active filter tile clears back to Total.
    fix.click();
    await settle(f);
    expect(f.componentInstance.presses).toBe(3);
    expect(f.componentInstance.status()).toBe('');
    expect(fix.getAttribute('aria-pressed')).toBe('false');
    expect(total.getAttribute('aria-pressed')).toBe('true');
  });

  it('filter chips: clicking the active chip falls back to "All"', async () => {
    const f = TestBed.createComponent(ControlledHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const chips = () => [...el.querySelectorAll('#cats button')] as HTMLButtonElement[];
    expect(chips().map((b) => b.getAttribute('aria-pressed'))).toEqual(['true', 'false']);
    chips()[1].click();
    await settle(f);
    expect(f.componentInstance.category()).toBe('roads');
    expect(chips().map((b) => b.getAttribute('aria-pressed'))).toEqual(['false', 'true']);
    chips()[1].click();
    await settle(f);
    expect(f.componentInstance.category()).toBe('');
    expect(chips().map((b) => b.getAttribute('aria-pressed'))).toEqual(['true', 'false']);
    // "All" while active stays active.
    chips()[0].click();
    await settle(f);
    expect(chips().map((b) => b.getAttribute('aria-pressed'))).toEqual(['true', 'false']);
  });
});

describe('ui-filter-tag / ui-pager / boxed ui-notice / ui-list-card asideWide', () => {
  it('filter tags: removable, locked (no remove) and link tones', async () => {
    const f = TestBed.createComponent(PartsHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const x = el.querySelector('#rm button') as HTMLButtonElement;
    expect(x.getAttribute('aria-label')).toBe('Remove');
    x.click();
    expect(f.componentInstance.removed).toBe(1);
    expect(el.querySelector('#lock button')).toBeNull();
    expect(el.querySelector('#lock .ui-ft')?.getAttribute('data-tone')).toBe('locked');
    expect(el.querySelector('#jump a')?.getAttribute('href')).toBe('/issues/42');
  });

  it('pager: first/prev disabled on page 1, last only with a known total, size change emits', async () => {
    const f = TestBed.createComponent(PartsHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const btns = () => [...el.querySelectorAll('#pg nav button')] as HTMLButtonElement[];
    expect(el.querySelector('#pg nav')?.getAttribute('aria-label')).toBe('Pagination');
    expect(btns().length).toBe(3);
    expect(btns()[0].disabled).toBe(true);
    expect(btns()[1].disabled).toBe(true);
    btns()[2].click();
    expect(f.componentInstance.log).toEqual(['next']);

    f.componentInstance.page.set(3);
    f.componentInstance.last.set(3);
    f.componentInstance.more.set(false);
    await settle(f);
    expect(btns().length).toBe(4);
    expect(el.querySelector('#pg .ui-pg-label')?.textContent).toContain('/ 3');
    expect(btns()[2].disabled).toBe(true);
    expect(btns()[3].disabled).toBe(true);
    btns()[0].click();
    btns()[1].click();
    const sel = el.querySelector('#pg select') as HTMLSelectElement;
    sel.value = '50';
    sel.dispatchEvent(new Event('change'));
    expect(f.componentInstance.log).toEqual(['next', 'first', 'prev', 'size:50']);
  });

  it('boxed notice and wide-only aside render their flags', async () => {
    const f = TestBed.createComponent(PartsHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const nt = el.querySelector('#box .ui-nt')!;
    expect(nt.getAttribute('data-tone')).toBe('warn');
    expect(nt.hasAttribute('data-boxed')).toBe(true);
    expect(nt.getAttribute('role')).toBe('note');
    expect(el.querySelector('#lc article')?.classList.contains('ui-lc--aside-wide')).toBe(true);
  });
});
