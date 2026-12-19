import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { AsyncComponent, type AsyncState } from './async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort, compareSorted, pageWindow } from './data-table.component';
import { FilterChipsComponent, type FilterChipOption } from './filter-chips.component';
import { ListCardComponent } from './list-card.component';
import { NoticeComponent } from './notice.component';
import { PageHeaderComponent } from './page-header.component';
import { PageComponent } from './page.component';
import { StatTileComponent } from './stat-tile.component';

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([])] }));
afterEach(() => TestBed.resetTestingModule());

@Component({
  imports: [PageComponent, PageHeaderComponent, NoticeComponent, ListCardComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-page width="narrow">
      <ui-page-header title="Citizen issues" subtitle="குரல் கொடுங்கள்" eyebrow="Board"><span actions id="act">A</span></ui-page-header>
      <ui-notice>Independent platform</ui-notice>
      <ui-notice tone="warn" live title="Heads up">Provisional</ui-notice>
      <ui-list-card title="Pothole" description="Deep pothole" [link]="['/issues', 7]" trailing="2d ago">
        <span badges id="badge">Unverified</span>
        <span meta id="meta">Chennai</span>
      </ui-list-card>
      <ui-list-card title="No link" />
    </ui-page>
  `,
})
class LayoutHost {}

describe('ui-page / ui-page-header / ui-notice / ui-list-card', () => {
  it('renders the page head, notes and cards with the right semantics', async () => {
    const f = TestBed.createComponent(LayoutHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;

    expect(el.querySelector('ui-page')?.getAttribute('data-width')).toBe('narrow');
    // A real <h1> (step 3a: the hospitals title was an <h2>; SEO + a11y want the element).
    const h = el.querySelector('ui-page-header h1')!;
    expect(h).not.toBeNull();
    expect(h.textContent?.trim()).toBe('Citizen issues');
    expect(el.querySelector('ui-page-header [lang="ta"]')?.textContent).toContain('குரல்');
    expect(el.querySelector('ui-page-header #act')).not.toBeNull();

    const notes = el.querySelectorAll('ui-notice [data-slot="alert"]');
    expect(notes[0].getAttribute('role')).toBe('note');
    expect(notes[1].getAttribute('role')).toBe('status');
    expect(notes[1].getAttribute('data-tone')).toBe('warn');
    expect(notes[1].textContent).toContain('Heads up');

    const cards = el.querySelectorAll('ui-list-card');
    const link = cards[0].querySelector('a.ui-lc-link') as HTMLAnchorElement;
    expect(link.getAttribute('href')).toBe('/issues/7');
    expect(link.textContent?.trim()).toBe('Pothole');
    expect(cards[0].querySelector('#badge')).not.toBeNull();
    expect(cards[0].querySelector('#meta')).not.toBeNull();
    expect(cards[0].textContent).toContain('2d ago');
    expect(cards[1].querySelector('a')).toBeNull();
    expect(cards[1].querySelector('[role="heading"]')?.getAttribute('aria-level')).toBe('3');
  });
});

@Component({
  imports: [StatTileComponent, FilterChipsComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-stat-tile id="sel" [value]="94" label="Unverified" tone="pending" selectable [(selected)]="on" />
    <ui-stat-tile id="ro" value="1%" label="Resolved rate" [trend]="{ direction: 'up', text: '+1' }" />
    <ui-stat-tile id="load" [loading]="true" label="x" />
    <ui-filter-chips id="single" [options]="opts" [(value)]="single" ariaLabel="Category" />
    <ui-filter-chips id="multi" multiple [options]="opts" [(value)]="multi" />
  `,
})
class FilterHost {
  readonly on = signal(false);
  readonly single = signal<string | string[] | null>('all');
  readonly multi = signal<string | string[] | null>([]);
  readonly opts: FilterChipOption[] = [
    { value: 'all', label: 'All', count: 12 },
    { value: 'roads', label: 'Roads', count: 4, accent: 'var(--earth-ochre)' },
    { value: 'water', label: 'Water' },
  ];
}

describe('ui-stat-tile / ui-filter-chips (helm toggle / toggle-group)', () => {
  it('stat tile: selectable is a pressed-state button; plain and loading tiles are not', async () => {
    const f = TestBed.createComponent(FilterHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const btn = el.querySelector('#sel button') as HTMLButtonElement;
    expect(btn.getAttribute('aria-pressed')).toBe('false');
    expect(btn.textContent).toContain('94');
    btn.click();
    await settle(f);
    expect(f.componentInstance.on()).toBe(true);
    expect(btn.getAttribute('aria-pressed')).toBe('true');
    expect(el.querySelector('#ro button')).toBeNull();
    expect(el.querySelector('#ro .ui-st-trend')?.getAttribute('data-good')).toBe('true');
    expect(el.querySelector('#load [data-slot="skeleton"]')).not.toBeNull();
  });

  it('filter chips: single select swaps, multiple toggles, counts and group label render', async () => {
    const f = TestBed.createComponent(FilterHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const group = el.querySelector('#single [role="group"]')!;
    expect(group.getAttribute('aria-label')).toBe('Category');
    const chips = (id: string) => [...el.querySelectorAll(`#${id} button`)] as HTMLButtonElement[];
    expect(chips('single').map((b) => b.getAttribute('aria-pressed'))).toEqual(['true', 'false', 'false']);
    expect(chips('single')[0].textContent).toContain('12');

    chips('single')[1].click();
    await settle(f);
    expect(f.componentInstance.single()).toBe('roads');
    expect(chips('single').map((b) => b.getAttribute('aria-pressed'))).toEqual(['false', 'true', 'false']);

    chips('multi')[1].click();
    chips('multi')[2].click();
    await settle(f);
    expect(f.componentInstance.multi()).toEqual(['roads', 'water']);
    chips('multi')[1].click();
    await settle(f);
    expect(f.componentInstance.multi()).toEqual(['water']);
  });
});

interface Row { id: number; name: string; open: number }

@Component({
  imports: [DataTableComponent, DataTableCellDirective, AsyncComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-data-table [columns]="cols" [rows]="rows" [rowKey]="key" caption="Districts"
      [(sort)]="sort" [(page)]="page" [(pageSize)]="size" [pageSizes]="[2, 5]">
      <ng-template uiCell="name" let-row><b class="nm">{{ row.name }}</b></ng-template>
    </ui-data-table>
    <ui-async [state]="state()" (retry)="retries = retries + 1"><p id="content">Loaded</p></ui-async>
  `,
})
class TableHost {
  readonly cols: DataTableColumn<Row>[] = [
    { key: 'name', header: 'District', sortable: true },
    { key: 'open', header: 'Open', sortable: true, align: 'end' },
  ];
  readonly rows: Row[] = [
    { id: 1, name: 'Chennai', open: 19 }, { id: 2, name: 'Salem', open: 4 }, { id: 3, name: 'Madurai', open: 5 },
    { id: 4, name: 'Coimbatore', open: 10 }, { id: 5, name: 'Erode', open: 1 },
  ];
  readonly key = (r: Row) => r.id;
  readonly sort = signal<DataTableSort | null>(null);
  readonly page = signal(1);
  readonly size = signal(2);
  readonly state = signal<AsyncState>('loading');
  retries = 0;
}

describe('ui-data-table (helm table + pagination) / ui-async', () => {
  it('client mode sorts (aria-sort), pages, and resizes', async () => {
    const f = TestBed.createComponent(TableHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const names = () => [...el.querySelectorAll('tbody .nm')].map((n) => n.textContent);
    expect(el.querySelector('caption')?.textContent).toBe('Districts');
    expect(names()).toEqual(['Chennai', 'Salem']);

    const ths = el.querySelectorAll('th');
    (ths[1].querySelector('button') as HTMLButtonElement).click(); // Open asc
    await settle(f);
    expect(ths[1].getAttribute('aria-sort')).toBe('ascending');
    expect(names()).toEqual(['Erode', 'Salem']);
    (ths[1].querySelector('button') as HTMLButtonElement).click(); // Open desc
    await settle(f);
    expect(ths[1].getAttribute('aria-sort')).toBe('descending');
    expect(names()).toEqual(['Chennai', 'Coimbatore']);

    const next = el.querySelector('[aria-label="Next page"]') as HTMLButtonElement;
    next.click();
    await settle(f);
    expect(f.componentInstance.page()).toBe(2);
    expect(names()).toEqual(['Madurai', 'Salem']);
    expect(el.querySelector('[aria-current="page"]')?.textContent?.trim()).toBe('2');
    expect(el.querySelector('.ui-dt-range')?.textContent).toContain('3–4');

    const select = el.querySelector('.ui-dt-size select') as HTMLSelectElement;
    select.value = '5';
    select.dispatchEvent(new Event('change'));
    await settle(f);
    expect(f.componentInstance.size()).toBe(5);
    expect(f.componentInstance.page()).toBe(1);
    expect(names().length).toBe(5);
    expect((el.querySelector('[aria-label="Next page"]') as HTMLButtonElement).disabled).toBe(true);
  });

  it('async: skeleton → empty → error (retry) → content', async () => {
    const f = TestBed.createComponent(TableHost);
    const h = f.componentInstance;
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const host = el.querySelector('ui-async')!;
    expect(host.getAttribute('aria-busy')).toBe('true');
    expect(host.querySelectorAll('[data-slot="skeleton"]').length).toBe(3);

    h.state.set('empty');
    await settle(f);
    expect(host.getAttribute('aria-busy')).toBeNull();
    expect(host.textContent).toContain('Nothing to show yet.');

    h.state.set('error');
    await settle(f);
    expect(host.querySelector('[role="alert"]')?.textContent).toContain('Something went wrong.');
    (host.querySelector('button') as HTMLButtonElement).click();
    expect(h.retries).toBe(1);

    h.state.set('ready');
    await settle(f);
    expect(host.querySelector('#content')?.textContent).toBe('Loaded');
  });

  it('pageWindow elides long ranges', () => {
    expect(pageWindow(1, 5)).toEqual([1, 2, 3, 4, 5]);
    expect(pageWindow(5, 20)).toEqual([1, 0, 4, 5, 6, 0, 20]);
    expect(pageWindow(1, 20)).toEqual([1, 2, 0, 20]);
    expect(pageWindow(20, 20)).toEqual([1, 0, 19, 20]);
  });
});

describe('data table sort', () => {
  it('puts empty cells last in both directions', () => {
    const vals = [3, null, 10, undefined, 1];
    expect([...vals].sort((a, b) => compareSorted(a, b, 'asc'))).toEqual([1, 3, 10, null, undefined]);
    expect([...vals].sort((a, b) => compareSorted(a, b, 'desc'))).toEqual([10, 3, 1, null, undefined]);
    expect(['b10', 'b9', null].sort((a, b) => compareSorted(a, b, 'desc'))).toEqual(['b10', 'b9', null]);
  });
});
