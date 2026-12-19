import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { beforeEach, describe, expect, it } from 'vitest';
import { I18nService } from '../core/i18n/i18n.service';
import { TA } from '../core/i18n/translations';
import { DASHBOARD_TA } from './dashboard/dashboard.i18n';
import { BreadcrumbComponent, type Crumb } from './detail/breadcrumb.component';
import { departmentTabs } from './detail/department-tabs';
import { DetailMapComponent } from './detail/detail-map.component';
import { DetailPageComponent } from './detail/detail-page.component';
import { DETAIL_TA } from './detail/detail.i18n';
import { nameInitials } from './display-text';
import { PageHeaderComponent } from './page-header.component';
import { PanelComponent } from './panel.component';
import { StatTileComponent } from './stat-tile.component';

// Consistent detail pages: the layout (breadcrumb, header action order, KPI
// strip, main + rail), the breadcrumb, the location mini map and the lazy
// Tamil dictionary.

@Component({
  imports: [DetailPageComponent, BreadcrumbComponent, PageHeaderComponent, StatTileComponent, PanelComponent, DetailMapComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-detail-page id="page" [fallbackTitle]="ready() ? '' : 'Hospital'">
      <ui-breadcrumb id="crumbs" [items]="crumbs()" />
      @if (ready()) {
        <div class="dt-content">
          <ui-page-header class="dt-head" title="CBCID SOUTH">
            <p meta class="dt-meta" id="meta"><span>Chennai</span></p>
            <a actions class="dt-primary" id="primary" href="/report">Report an issue here</a>
            <a actions class="dt-link" id="link" href="/x">Secondary</a>
          </ui-page-header>
          <div class="dt-kpis">
            <ui-stat-tile id="dash" wrap tone="resolved" value="—" label="Beds" />
            <ui-stat-tile id="no" wrap unavailable value="No" label="Emergency" />
          </div>
          <div class="dt-body" id="body">
            <div class="dt-main"><ui-panel [level]="2" title="Main"><p>Body</p></ui-panel></div>
            @if (rail()) {
              <aside class="dt-rail" id="rail">
                <ui-panel [level]="2" title="Location">
                  <ui-detail-map id="map" [lat]="lat()" [lng]="80.27" title="GH" address="Park Town" emptyText="No place on record." />
                </ui-panel>
              </aside>
            }
          </div>
        </div>
      }
    </ui-detail-page>
  `,
})
class Host {
  readonly ready = signal(true);
  readonly rail = signal(true);
  readonly lat = signal<number | null>(13.08);
  readonly crumbs = signal<Crumb[]>([
    { label: 'Police directory', link: '/government/police' },
    { label: 'Not a link' },
    { label: 'CBCID SOUTH' },
  ]);
}

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([])] }));

describe('ui-detail-page', () => {
  it('orders header actions secondary → primary, whatever the source order', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const order = (id: string) => getComputedStyle(el.querySelector('#' + id)!).order;
    expect([order('link'), order('primary')]).toEqual(['2', '3']);
  });

  it('lays the body out as main + rail, and one column without a rail', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const body = () => getComputedStyle(el.querySelector('#body')!);
    expect(el.querySelector('#rail')).not.toBeNull();
    // One explicit column; the rail flows into an implicit second column.
    expect(body().display).toBe('grid');
    expect(body().gridTemplateColumns).not.toContain('21rem');
    expect(body().gridAutoFlow).toBe('column');
    f.componentInstance.rail.set(false);
    await settle(f);
    expect(el.querySelector('#rail')).toBeNull();
  });

  it('keeps one h1: the header when ready, the visually hidden fallback while loading / not found', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelectorAll('h1').length).toBe(1);
    expect(el.querySelector('h1')!.classList.contains('sr-only')).toBe(false);
    f.componentInstance.ready.set(false);
    await settle(f);
    const h1s = el.querySelectorAll('h1');
    expect(h1s.length).toBe(1);
    expect(h1s[0].classList.contains('sr-only')).toBe(true);
    expect(h1s[0].textContent?.trim()).toBe('Hospital');
  });

  it('shows "—" and "No" KPI values as unavailable (muted, no tone)', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    for (const id of ['dash', 'no']) {
      const num = el.querySelector(`#${id} .ui-st-num`)!;
      expect(num.hasAttribute('data-unavailable'), id).toBe(true);
      expect(num.getAttribute('data-tone'), id).toBeNull();
    }
  });
});

describe('ui-breadcrumb', () => {
  it('links the trail, marks only the last crumb as the page and display-cases labels', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const nav = (f.nativeElement as HTMLElement).querySelector('#crumbs nav')!;
    expect(nav.getAttribute('aria-label')).toBe('Breadcrumb');
    const links = nav.querySelectorAll('a');
    expect(links.length).toBe(1);
    expect(links[0].getAttribute('href')).toBe('/government/police');
    const current = nav.querySelectorAll('[aria-current="page"]');
    expect(current.length).toBe(1);
    expect(current[0].textContent?.trim()).toBe('CBCID South');
    expect(nav.textContent).toContain('Not a link');
  });

  it('drops empty crumbs (the record name before it loads)', async () => {
    const f = TestBed.createComponent(Host);
    f.componentInstance.crumbs.set([{ label: 'Hospitals', link: '/hospitals' }, { label: '' }]);
    await settle(f);
    const nav = (f.nativeElement as HTMLElement).querySelector('#crumbs nav')!;
    expect(nav.querySelectorAll('li[data-slot="breadcrumb-item"], li').length).toBeGreaterThan(0);
    const current = nav.querySelector('[aria-current="page"]')!;
    expect(current.textContent?.trim()).toBe('Hospitals');
  });
});

describe('ui-detail-map', () => {
  it('shows the address and an "Open in maps" link for a point', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const map = (f.nativeElement as HTMLElement).querySelector('#map')!;
    expect(map.textContent).toContain('Park Town');
    const a = map.querySelector('a.ui-dm-link') as HTMLAnchorElement;
    expect(a.href).toContain('query=13.08,80.27');
    expect(a.target).toBe('_blank');
    expect(map.querySelector('.ui-dm-map')).not.toBeNull();
  });

  it('without coordinates shows only the address (no map, no maps link)', async () => {
    const f = TestBed.createComponent(Host);
    f.componentInstance.lat.set(null);
    await settle(f);
    const map = (f.nativeElement as HTMLElement).querySelector('#map')!;
    expect(map.querySelector('.ui-dm-map')).toBeNull();
    expect(map.querySelector('a.ui-dm-link')).toBeNull();
    expect(map.textContent).toContain('Park Town');
  });
});

describe('detail helpers', () => {
  it('displayCase keeps TN Police unit acronyms (CBCID, SBCID, EOW …)', async () => {
    const { displayCase } = await import('./display-text');
    expect(displayCase('CBCID SOUTH')).toBe('CBCID South');
    expect(displayCase('SBCID INTELLIGENCE')).toBe('SBCID Intelligence');
    expect(displayCase('EOW CHENNAI')).toBe('EOW Chennai');
  });

  it('nameInitials skips single-letter initials', () => {
    expect(nameInitials('M. HARISH KUMAR')).toBe('HK');
    expect(nameInitials('C. Joseph Vijay')).toBe('JV');
    expect(nameInitials('')).toBe('?');
  });

  it('departmentTabs links the reference page, its public record and its budget', () => {
    const i18n = TestBed.inject(I18nService);
    const tabs = departmentTabs('health', i18n);
    expect(tabs.map((t) => t.key)).toEqual(['overview', 'record', 'budget']);
    expect(tabs[0].link).toEqual(['/departments', 'health']);
    expect(tabs[1].link).toEqual(['/departments', 'health', 'dashboard']);
    expect(tabs[2].link).toEqual(['/departments', 'health', 'budget']);
  });
});

describe('DETAIL_TA', () => {
  it('is lazy (not in the main TA), does not overlap the dashboard dictionary, and every entry is Tamil', () => {
    for (const [k, v] of Object.entries(DETAIL_TA)) {
      expect(k in TA, k).toBe(false);
      expect(k in DASHBOARD_TA, k).toBe(false);
      expect(/[஀-௿]/.test(v), k).toBe(true);
    }
  });
});
