import { Component, OnInit, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideDynamicIcon, LucideMapPin, LucideChevronRight } from '@lucide/angular';
import { CIVIC_MODULES, CIVIC_MODULE_GROUPS, CivicModule, CivicModuleGroup } from '../../core/modules/civic-modules';
import { AppConfigService } from '../../core/config/app-config.service';
import { PlaceContextService } from '../../core/place/place-context.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { PanelComponent } from '../../ui/panel.component';
import { PageHeaderComponent } from '../../ui/page-header.component';

/**
 * Explore — the "understand your government & state" hub. It renders every
 * civic module from the registry as a tile, grouped by category. Because the
 * tiles (and the sidebar's Explore section) come from the same CIVIC_MODULES
 * list, dropping in a future department costs one registry entry and zero
 * layout changes. Place-aware modules pick up an "in your area" badge once the
 * citizen has saved a district. Layout: `ui-dashboard-page` (no eyebrow; the
 * area link is the header's secondary action), one plain level-2 `ui-panel`
 * per group.
 */
@Component({
  selector: 'app-explore',
  imports: [
    RouterLink, DashboardPageComponent, PageHeaderComponent, PanelComponent, HlmCard, HlmBadge, HlmButton,
    LucideDynamicIcon, LucideMapPin, LucideChevronRight,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head"
        [title]="i18n.t('Know your government & Tamil Nadu')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'ஆராயுங்கள்'"
        [description]="i18n.t('Everything that helps you understand who governs — and how your area is run.')">
        @if (place(); as p) {
          <a actions hlmBtn variant="outline" size="sm" class="db-link" routerLink="/profile" [title]="i18n.t('Change your area')">
            <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>{{ p.acName || p.districtName }}
          </a>
        } @else {
          <a actions hlmBtn variant="outline" size="sm" class="db-link" routerLink="/profile">
            <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Set your area') }}
          </a>
        }
      </ui-page-header>

      @for (group of groups(); track group.key) {
        <ui-panel plain [level]="2" [title]="i18n.t(group.key)" [count]="group.modules.length">
          <ul class="ex-grid">
            @for (m of group.modules; track m.id) {
              <li>
                <a hlmCard class="ex-tile" [routerLink]="m.route">
                  <span class="ex-tile-top">
                    <span class="ex-tile-icon"><svg [lucideIcon]="m.icon" aria-hidden="true"></svg></span>
                    <svg lucideChevronRight class="ex-tile-arrow" aria-hidden="true"></svg>
                  </span>
                  <span class="ex-tile-label">{{ i18n.t(m.label) }}</span>
                  @if (m.placeAware && hasPlace()) {
                    <span hlmBadge variant="brand" class="ex-badge">{{ i18n.t('In your area') }}</span>
                  }
                  <span class="ex-tile-blurb">{{ i18n.t(m.blurb) }}</span>
                </a>
              </li>
            }
          </ul>
        </ui-panel>
      }
    </ui-dashboard-page>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    .ex-grid {
      list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm);
      grid-template-columns: repeat(auto-fill, minmax(min(13rem, 100%), 1fr));
    }
    .ex-grid > li { display: flex; min-width: 0; }
    /* Unlayered: beats the helm card recipe (padding / gap / radius). */
    .ex-tile {
      flex: 1; display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0;
      padding: var(--ds-space-md); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
      color: inherit; text-decoration: none; transition: border-color 0.12s, box-shadow 0.12s, background 0.12s;
    }
    .ex-tile:hover { border-color: var(--border-strong); background: var(--surface-hover); box-shadow: var(--ds-shadow-md); }
    .ex-tile:focus-visible { outline: none; border-color: var(--brand); box-shadow: var(--focus-ring); }
    .ex-tile-top { display: flex; align-items: center; justify-content: space-between; margin-bottom: var(--ds-space-2xs); }
    .ex-tile-icon {
      display: grid; place-items: center; width: 2.25rem; height: 2.25rem;
      border-radius: var(--ds-radius-md); background: var(--surface-muted); color: var(--text-brand);
    }
    .ex-tile-icon svg { width: 1.1rem; height: 1.1rem; }
    .ex-tile-arrow { width: 1rem; height: 1rem; color: var(--text-muted); }
    .ex-tile-label { font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); line-height: var(--ds-text-card-title-leading); color: var(--text-primary); }
    .ex-tile-blurb { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .ex-badge { align-self: flex-start; }
  `],
})
export class ExploreComponent implements OnInit {
  readonly i18n = injectDashboardI18n();
  private readonly appConfig = inject(AppConfigService);
  private readonly placeCtx = inject(PlaceContextService);

  readonly place = this.placeCtx.place;
  readonly hasPlace = this.placeCtx.hasPlace;

  /** Registry → groups, dropping any module whose feature flag is off. */
  readonly groups = computed<{ key: CivicModuleGroup; modules: CivicModule[] }[]>(() => {
    this.appConfig.config(); // re-evaluate when config arrives
    const visible = CIVIC_MODULES.filter((m) => !m.flag || this.appConfig.featureFlag(m.flag, true));
    return CIVIC_MODULE_GROUPS
      .map((key) => ({ key, modules: visible.filter((m) => m.group === key) }))
      .filter((g) => g.modules.length > 0);
  });

  ngOnInit(): void {
    this.placeCtx.ensureLoaded();
  }
}
