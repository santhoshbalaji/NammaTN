import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { LucideExternalLink, LucideMapPin } from '@lucide/angular';
import { MapPoint, TnPointMapComponent } from '../../shared/maps/tn-point-map.component';
import { injectDetailI18n } from './detail.i18n';

/**
 * `ui-detail-map` — the location block of a detail page's right rail: a
 * compact `ui-map-frame` mini map (the round-1 frame: bare TN outline, the
 * record's district framed, one pin, Layers / home / zoom) loaded when it
 * scrolls into view, then the address and an "Open in maps" link.
 *
 *   <ui-panel [title]="i18n.t('Location')" [level]="2">
 *     <ui-detail-map [lat]="d.latitude" [lng]="d.longitude" [title]="d.name" [district]="d.districtName"
 *       [address]="d.address" />
 *   </ui-panel>
 *
 * Without coordinates it shows only the address (or the `emptyText`), so a
 * page can always render its Location panel.
 */
@Component({
  selector: 'ui-detail-map',
  imports: [TnPointMapComponent, LucideMapPin, LucideExternalLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-detail-map' },
  template: `
    @if (point(); as p) {
      <div class="ui-dm-map">
        @defer (on viewport) {
          <app-tn-point-map size="compact" focusFirst [points]="[p]" [basemaps]="['outline', 'streets']"
            [ariaLabel]="i18n.t('Map showing where this is') + ': ' + title()" />
        } @placeholder {
          <div class="ui-dm-skel" aria-hidden="true"></div>
        }
      </div>
    }
    @if (address()) {
      <p class="ui-dm-line"><svg lucideMapPin aria-hidden="true"></svg><span>{{ address() }}</span></p>
    } @else if (!point() && emptyText()) {
      <p class="ui-dm-line ui-dm-line--muted">{{ emptyText() }}</p>
    }
    @if (mapsUrl(); as url) {
      <a class="ui-dm-link" [href]="url" target="_blank" rel="noopener noreferrer">
        <svg lucideExternalLink aria-hidden="true"></svg>{{ i18n.t('Open in maps') }}<span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span>
      </a>
    }
  `,
  styles: [`
    :host { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
    .ui-dm-map { height: 15rem; min-width: 0; border-radius: var(--ds-radius-md); overflow: hidden; isolation: isolate; }
    .ui-dm-map ::ng-deep ui-map-frame[data-size='compact'] { height: 100%; min-height: 0; }
    .ui-dm-skel { height: 100%; background: var(--surface-muted); }
    .ui-dm-line {
      display: flex; align-items: flex-start; gap: var(--ds-space-xs); margin: 0;
      font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-primary); overflow-wrap: anywhere;
    }
    .ui-dm-line svg { width: 1rem; height: 1rem; flex-shrink: 0; margin-top: 0.15rem; color: var(--text-muted); }
    .ui-dm-line--muted { color: var(--text-secondary); }
    .ui-dm-link {
      display: inline-flex; align-items: center; gap: 0.35rem; align-self: flex-start;
      font-size: var(--ds-text-meta); font-weight: 600; color: var(--text-brand); text-decoration: none;
    }
    .ui-dm-link:hover { text-decoration: underline; }
    .ui-dm-link:focus-visible { outline: none; border-radius: var(--ds-radius-sm); box-shadow: var(--focus-ring); }
    .ui-dm-link svg { width: 0.875rem; height: 0.875rem; }
  `],
})
export class DetailMapComponent {
  protected readonly i18n = injectDetailI18n();
  readonly lat = input<number | null | undefined>(null);
  readonly lng = input<number | null | undefined>(null);
  /** The record's display name (pin tooltip, map label). */
  readonly title = input('');
  /** District name — frames the record's district on the outline map. */
  readonly district = input<string | null | undefined>(null);
  readonly address = input<string | null | undefined>('');
  /** Shown when there is neither a point nor an address (translated). */
  readonly emptyText = input('');

  protected readonly point = computed<MapPoint | null>(() => {
    const lat = this.lat();
    const lng = this.lng();
    if (lat == null || lng == null || !Number.isFinite(lat) || !Number.isFinite(lng) || (lat === 0 && lng === 0)) return null;
    return { id: 'record', lat, lng, color: '--brand', radius: 7, halo: '--brand-soft', title: this.title(), district: this.district() ?? null };
  });

  protected readonly mapsUrl = computed(() => {
    const p = this.point();
    return p ? `https://www.google.com/maps/search/?api=1&query=${p.lat},${p.lng}` : '';
  });
}
