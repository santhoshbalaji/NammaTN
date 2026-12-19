import { ChangeDetectionStrategy, Component, NO_ERRORS_SCHEMA } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { LucideBuilding2 } from '@lucide/angular';
import { of } from 'rxjs';
import { describe, expect, it } from 'vitest';
import { TA } from '../core/i18n/translations';
import { IssueService } from '../core/issues/issue.service';
import { OfficialService } from '../core/official/official.service';
import { PortalShellComponent } from '../shared/portal-shell/portal-shell.component';
import { IssueQueueComponent } from '../shared/issue-queue/issue-queue.component';
import { IssuesMapComponent } from '../pages/issues/issues-map.component';
import { UiEditableTableImports } from './editable-table';
import { MapPageComponent } from './map-page.component';
import { STAFF_TA } from './staff/staff.i18n';
import { TabNavComponent } from './dashboard/tab-nav.component';

// Round 5 (staff portals + admin): the portal shell's header order and link
// tabs, the contained map page, the pinned actions column, the queue's
// deep-link filters and the lazy Tamil dictionary.

@Component({
  imports: [PortalShellComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<app-portal-shell [brand]="brand" [navItems]="nav" />`,
})
class ShellHost {
  brand = { title: 'Department Portal', subtitle: 'Tamil Nadu', icon: LucideBuilding2 };
  nav = [
    { label: 'Home', link: '/x', icon: LucideBuilding2 },
    { label: 'Issues', link: '/y', icon: LucideBuilding2 },
    { label: 'Hidden', link: '/z', icon: LucideBuilding2, visible: false },
  ];
}

describe('app-portal-shell (round 5)', () => {
  it('renders the section nav as ui-tab-nav link tabs without icons, hidden items dropped', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(ShellHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    const tabs = [...el.querySelectorAll('ui-tab-nav a[data-slot="tabs-trigger"]')];
    expect(tabs.map((a) => a.textContent?.trim())).toEqual(['Home', 'Issues']);
    expect(el.querySelectorAll('ui-tab-nav svg').length).toBe(0);
  });

  it('orders the header actions: context · language · theme · notifications · Citizen view · account', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()] });
    const f = TestBed.createComponent(ShellHost);
    f.detectChanges();
    const actions = (f.nativeElement as HTMLElement).querySelector('.ps__actions')!;
    const kids = [...actions.children];
    const at = (cls: string) => kids.findIndex((c) => c.classList.contains(cls));
    const seq = ['ps__extras', 'ps__lang', 'ps__theme', 'ps__citizen', 'ps__logout'].map(at);
    expect(seq.every((i) => i >= 0)).toBe(true);
    expect([...seq].sort((a, b) => a - b)).toEqual(seq);
  });
});

@Component({
  imports: [TabNavComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<ui-tab-nav [tabs]="[{ key: 'a', label: 'A', link: '/a', exact: true }, { key: 'b', label: 'B', link: '/b' }]" />`,
})
class TabsHost {}

describe('ui-tab-nav exact route tabs', () => {
  it('accepts per-tab exact matching (the portal root tab)', () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const f = TestBed.createComponent(TabsHost);
    f.detectChanges();
    expect((f.nativeElement as HTMLElement).querySelectorAll('a').length).toBe(2);
  });
});

@Component({
  imports: [MapPageComponent, UiEditableTableImports],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-map-page id="mp" contained><p class="mp-count">x</p><div mpMap></div></ui-map-page>
    <table><tbody><tr uiEditableRow [editing]="true"><td>1</td><td id="act" uiActionsCell>Save</td></tr></tbody></table>
  `,
})
class LayoutHost {}

describe('ui-map-page contained + uiActionsCell', () => {
  it('contained drops the viewport mode; the actions cell is sticky right', () => {
    const f = TestBed.createComponent(LayoutHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    const mp = el.querySelector('#mp')!;
    expect(mp.classList.contains('mp-contained')).toBe(true);
    expect(mp.classList.contains('mp-viewport')).toBe(false);
    const cell = el.querySelector('#act')!;
    expect(cell.hasAttribute('data-actions-cell')).toBe(true);
    expect(cell.className).toContain('sticky');
    expect(cell.className).toContain('right-0');
  });
});

describe('app-issue-queue deep links', () => {
  it('seeds district / status / deadline filters from the URL (insights "Open queue")', () => {
    const fetch = (f: Record<string, unknown>) => { seen.push(f); return of([]); };
    const seen: Record<string, unknown>[] = [];
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]), provideHttpClient(), provideHttpClientTesting(),
        { provide: ActivatedRoute, useValue: { snapshot: { queryParamMap: convertToParamMap({ districtId: '12', status: 'resolved', sla: 'breached' }) } } },
        { provide: IssueService, useValue: { categories: () => of([]) } },
        { provide: OfficialService, useValue: {} },
      ],
    });
    // jsdom has no ResizeObserver / canvas: the Leaflet map is not under test here.
    TestBed.overrideComponent(IssueQueueComponent, { remove: { imports: [IssuesMapComponent] }, add: { schemas: [NO_ERRORS_SCHEMA] } });
    const f = TestBed.createComponent(IssueQueueComponent);
    f.componentRef.setInput('fetch', fetch);
    f.componentRef.setInput('detailBase', '/department-portal/issues');
    f.detectChanges();
    expect(seen[0]).toMatchObject({ districtId: 12, status: 'resolved', slaState: 'breached', offset: 0 });
  });
});

describe('STAFF_TA', () => {
  it('has a Tamil value for every key and does not repeat the main dictionary', () => {
    for (const [k, v] of Object.entries(STAFF_TA)) {
      expect(v.trim().length, k).toBeGreaterThan(0);
      expect(TA[k], `"${k}" is already in TA`).toBeUndefined();
    }
  });
});
