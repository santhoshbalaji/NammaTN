import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { ListCardComponent } from './list-card.component';
import { MapPageComponent } from './map-page.component';
import { MapFrameComponent, MapLayersDirective, rampLegend, type MapLegendGroup } from './map/map-frame.component';
import { RankPanelComponent, type RankRow } from './rank-panel.component';

// Consistent map pages: the shared map frame, the map-page layout, the ranked
// companion panel and the pressable list card.

@Component({
  imports: [MapFrameComponent, MapLayersDirective, MapPageComponent, RankPanelComponent, ListCardComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-map-frame id="counted" [count]="count()" countLabel="sites on the map" note="Nothing mapped" [legend]="legend" [basemaps]="['outline']">
      <div class="ui-map-canvas"></div>
    </ui-map-frame>
    <ui-map-frame id="titled" pill="Tamil Nadu districts" pillHint="Tap a district" [basemaps]="['outline']">
      <div class="ui-map-canvas"></div>
      <div uiMapLayers><span id="extra">Rivers</span></div>
    </ui-map-frame>
    <ui-map-page id="page">
      <p id="list-content">List</p>
      <div mpMap id="map-slot">Map</div>
      <ui-rank-panel mpRail title="Hotspots" [rows]="rows" [selected]="selected()" (picked)="selected.set($event)" />
    </ui-map-page>
    <ui-list-card id="press" pressable [pressed]="pressed()" title="Madurai" (press)="pressed.set(!pressed())" />
  `,
})
class Host {
  readonly count = signal<number | null>(12);
  readonly selected = signal<string | null>(null);
  readonly pressed = signal(false);
  readonly legend: MapLegendGroup[] = [
    { title: 'Era', rows: [{ label: 'Chola', color: 'var(--heritage-era-chola)' }] },
    { title: 'Density', rows: rampLegend(['red', 'darkred'], ['1–5', '6+']) },
  ];
  readonly rows: RankRow[] = [
    { key: 'a', label: 'Chennai', value: 40 },
    { key: 'b', label: 'Madurai', value: 10 },
  ];
}

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([])] }));
afterEach(() => TestBed.resetTestingModule());

describe('map patterns', () => {
  it('ui-map-frame shows the count pill, falling back to the note when nothing is mapped', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#counted .umap-pill')?.textContent).toContain('12 sites on the map');
    f.componentInstance.count.set(0);
    await settle(f);
    expect(el.querySelector('#counted .umap-note')?.textContent).toContain('Nothing mapped');
    expect(el.querySelector('#titled .umap-pill')?.textContent).toContain('Tamil Nadu districts');
  });

  it('ui-map-frame legend is a collapsed chip that opens to its groups and marks', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const head = el.querySelector<HTMLButtonElement>('#counted .umap-legend-head')!;
    expect(head.getAttribute('aria-expanded')).toBe('false');
    expect(el.querySelector('#counted .umap-legend-body')).toBeNull();
    head.click();
    await settle(f);
    const groups = [...el.querySelectorAll('#counted .umap-legend-group')].map((g) => g.textContent?.trim());
    expect(groups).toEqual(['Era', 'Density']);
    expect(el.querySelector('#counted .umap-mark[data-mark="swatch"]')).not.toBeNull();
  });

  it('ui-map-frame shows Layers only with a choice to make (basemaps or extra layers)', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#counted .umap-layers-btn')).toBeNull();
    const btn = el.querySelector<HTMLButtonElement>('#titled .umap-layers-btn')!;
    expect(btn).not.toBeNull();
    expect(el.querySelector('#extra')).toBeNull();
    btn.click();
    await settle(f);
    expect(el.querySelector('#extra')?.textContent).toBe('Rivers');
  });

  it('ui-map-page projects the list, the map and the rail; showMap() flips the mobile view', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#page .mp-list #list-content')).not.toBeNull();
    expect(el.querySelector('#page .mp-rail .mp-map #map-slot')).not.toBeNull();
    expect(el.querySelector('#page .mp-rail ui-rank-panel')).not.toBeNull();
    const page = el.querySelector('#page')!;
    expect(page.classList.contains('mp-viewport')).toBe(true);
    expect(page.classList.contains('mp-m-map')).toBe(false);
    el.querySelector<HTMLButtonElement>('#page [data-view="map"]')!.click();
    await settle(f);
    expect(page.classList.contains('mp-m-map')).toBe(true);
  });

  it('ui-rank-panel ranks rows with relative bars and presses a row', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const rows = el.querySelectorAll<HTMLButtonElement>('ui-rank-panel .rk-row');
    expect(rows.length).toBe(2);
    expect(rows[0].querySelector('.rk-name')?.textContent).toBe('Chennai');
    const bars = [...el.querySelectorAll<HTMLElement>('ui-rank-panel .rk-bar i')].map((i) => i.style.width);
    expect(bars).toEqual(['100%', '25%']);
    rows[1].click();
    await settle(f);
    expect(f.componentInstance.selected()).toBe('b');
    expect(el.querySelectorAll('ui-rank-panel .rk-row')[1].getAttribute('data-state')).toBe('on');
  });

  it('ui-list-card pressable renders a stretched button title with aria-pressed', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const btn = el.querySelector<HTMLButtonElement>('#press button.ui-lc-link')!;
    expect(btn.textContent?.trim()).toBe('Madurai');
    expect(btn.getAttribute('aria-pressed')).toBeNull();
    btn.click();
    await settle(f);
    expect(btn.getAttribute('aria-pressed')).toBe('true');
  });
});
