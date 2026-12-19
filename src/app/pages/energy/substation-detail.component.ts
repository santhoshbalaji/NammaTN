import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideArrowRight, LucideMapPin, LucideMegaphone, LucideZap } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, displayCase, distinctParts } from '../../ui/display-text';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { MetaService } from '../../core/meta/meta.service';
import { isPlaceholderName, substationMeta } from '../../core/meta/page-meta';
import { EnergyPortalService } from '../energy-portal/energy-portal.service';
import { SubstationDetail } from '../energy-portal/energy-portal.models';

/** Public detail page for one power substation. Beyond the raw grid attributes
 *  it interprets them for a lay reader: the substation's role (transmission vs
 *  distribution), how heavily loaded it is (peak demand vs capacity), its
 *  transformer redundancy, where it draws power from, and its citizen-report
 *  track record — with a path to report a fault here. */
@Component({
  selector: 'app-substation-detail',
  imports: [
    RouterLink, PageHeaderComponent, PanelComponent, StatTileComponent, NoticeComponent, AsyncComponent, BreadcrumbComponent,
    DetailMapComponent, DetailPageComponent, DisplayCasePipe, HlmButton, HlmBadge, LucideArrowRight, LucideMapPin, LucideMegaphone, LucideZap,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Substation')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Power & energy'), link: '/energy' }, { label: data()?.name || '' }]" />

      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="2" [errorText]="error()" (retry)="load()">
        @if (data(); as s) {
          <ui-page-header class="dt-head" [title]="s.name | displayCase" [subtitle]="i18n.lang() === 'ta' ? '' : (s.nameLocal || '')">
            @if (s.districtName || s.utility) {
              <p meta class="dt-meta">
                @if (s.districtName) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ placeLine(s.districtName, s.talukName) }}</span> }
                @if (s.utility) { <span><svg lucideZap aria-hidden="true"></svg>{{ s.utility }}</span> }
              </p>
            }
            <div meta class="dt-badges">
              @if (s.voltageKv) { <span hlmBadge variant="brand">{{ s.voltageKv }} kV</span> }
              @if (roleKind(); as role) {
                <span hlmBadge variant="secondary">{{ role === 'transmission' ? i18n.t('Transmission substation') : i18n.t('Distribution substation') }}</span>
              }
            </div>
            <!-- Pre-fills the power-fault report with this substation's place:
                 district, map pin and its name as the location. -->
            <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report" [queryParams]="reportParams()">
              <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
            </a>
          </ui-page-header>

          <!-- Plain-language role -->
          @if (roleKind(); as role) {
            <ui-notice class="dt-notice">
              {{ role === 'transmission'
                ? i18n.t('Carries bulk power across the state at high voltage and steps it down for regional networks.')
                : i18n.t('Steps the voltage down to supply the local feeders that reach homes and businesses.') }}
            </ui-notice>
          }

          <!-- Stat grid -->
          <div class="dt-kpis" role="group" [attr.aria-label]="s.name | displayCase">
            <ui-stat-tile wrap [value]="fmtMva(s.capacityMva)" [label]="i18n.t('Capacity')" />
            <ui-stat-tile wrap [value]="fmtMva(s.maxDemandMva)" [label]="i18n.t('Peak demand')" />
            <ui-stat-tile wrap [value]="s.transformerCount ?? '—'" [label]="i18n.t('Transformers')"
              [hint]="s.transformerCount ? (s.transformerCount > 1 ? i18n.t('redundant') : i18n.t('single unit')) : ''" />
            <ui-stat-tile wrap [value]="s.outFeederCount ?? '—'" [label]="i18n.t('Outgoing lines')" />
            <ui-stat-tile wrap [value]="s.openIssues" [label]="i18n.t('Open issues')" [tone]="s.openIssues > 0 ? 'pending' : 'default'" />
            <ui-stat-tile wrap [value]="s.resolvedIssues" [label]="i18n.t('Resolved')" tone="resolved" />
          </div>

          <div class="dt-body">
            <div class="dt-main">
              <!-- Load / headroom gauge -->
              <ui-panel [title]="i18n.t('Peak load vs capacity')" [level]="2">
                @if (utilisation() != null) {
                  <span actions class="sd-load-pct" [attr.data-band]="loadBand()">{{ utilisation() }}%</span>
                }
                @if (utilisation() != null) {
                  <div class="sd-bar" aria-hidden="true"><span class="sd-bar-fill" [attr.data-band]="loadBand()" [style.width.%]="barWidth()"></span></div>
                  <p class="sd-note">
                    {{ s.maxDemandMva }} MVA {{ i18n.t('peak demand of') }} {{ s.capacityMva }} MVA {{ i18n.t('installed') }} — {{ headroomNote() }}
                  </p>
                } @else {
                  <p class="dt-muted">{{ i18n.t('Peak demand or capacity is not published for this substation.') }}</p>
                }
              </ui-panel>

              <!-- Powered from (incoming feeders) -->
              <ui-panel [title]="i18n.t('Powered from')" [level]="2" [count]="s.inFeeders?.length || null">
                @if (s.inFeeders?.length) {
                  <ul class="sd-feeders">
                    @for (f of s.inFeeders; track f) {
                      <li><svg lucideArrowRight class="sd-feeder-arrow" aria-hidden="true"></svg>{{ f }}</li>
                    }
                  </ul>
                } @else {
                  <p class="dt-muted">{{ i18n.t('Incoming lines are not published for this substation.') }}</p>
                }
              </ui-panel>
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Location and contact')">
              <ui-panel [title]="i18n.t('Location')" [level]="2">
                <ui-detail-map [lat]="s.latitude" [lng]="s.longitude" [title]="s.name | displayCase" [district]="s.districtName"
                  [emptyText]="i18n.t('Location not yet on record.')" />
              </ui-panel>
              <ui-panel [title]="i18n.t('Responsible authority')" [level]="2">
                <dl class="dt-facts">
                  <div><dt>{{ i18n.t('Maintained by') }}</dt><dd>{{ s.ownerDepartmentName || i18n.t('Energy Department') }}</dd></div>
                  @if (s.utility) { <div><dt>{{ i18n.t('Utility') }}</dt><dd>{{ s.utility }}</dd></div> }
                  @if (s.circleName) { <div><dt>{{ i18n.t('Circle') }}</dt><dd>{{ s.circleName | displayCase }}</dd></div> }
                </dl>
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .sd-load-pct { font-size: var(--ds-text-card-title); font-weight: 700; color: var(--status-resolved-fg); }
    .sd-load-pct[data-band='mid'] { color: var(--status-pending-fg); }
    .sd-load-pct[data-band='high'], .sd-load-pct[data-band='over'] { color: var(--status-critical-fg); }
    .sd-bar { height: 0.5rem; background: var(--surface-muted); border-radius: var(--ds-radius-pill); overflow: hidden; }
    .sd-bar-fill { display: block; height: 100%; border-radius: var(--ds-radius-pill); background: var(--status-resolved-fg); transition: width 0.4s ease; }
    .sd-bar-fill[data-band='mid'] { background: var(--status-pending-fg); }
    .sd-bar-fill[data-band='high'], .sd-bar-fill[data-band='over'] { background: var(--status-critical-fg); }
    .sd-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .sd-feeders { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .sd-feeders li { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-primary); }
    .sd-feeder-arrow { width: 0.85rem; height: 0.85rem; flex-shrink: 0; color: var(--text-muted); }
  `],
})
export class SubstationDetailComponent implements OnInit {
  private readonly energy = inject(EnergyPortalService);
  private readonly route = inject(ActivatedRoute);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly meta = inject(MetaService);
  readonly i18n = injectDetailI18n();

  readonly data = signal<SubstationDetail | null>(null);
  readonly loading = signal(true);
  readonly error = signal('');
  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.error() ? 'error' : 'ready');

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    if (!id) { this.error.set(this.i18n.t('Substation not found.')); this.loading.set(false); this.meta.noindex(); return; }
    this.loading.set(true);
    this.error.set('');
    this.energy.substation(id).subscribe({
      next: (d) => {
        this.data.set(d);
        this.loading.set(false);
        if (isPlaceholderName(d.name)) this.meta.noindex();
        this.meta.set(substationMeta(d, this.i18n));
        this.cdr.markForCheck();
      },
      error: (e: { status?: number }) => {
        this.error.set(this.i18n.t('Could not load this substation.'));
        this.loading.set(false);
        if (e?.status === 404) this.meta.noindex(); // missing/deactivated; transient errors stay indexable
        this.cdr.markForCheck();
      },
    });
  }

  /** "District · Taluk" with case-insensitive repeats dropped. */
  placeLine(...parts: (string | null | undefined)[]): string {
    return distinctParts(parts).join(' · ');
  }

  /** /report deep link: the power category, pre-filled with this substation's
   *  district, map pin and name (the report form's facility-location prefill). */
  readonly reportParams = computed(() => {
    const s = this.data();
    if (!s) return { category: 'electricity' };
    return {
      category: 'electricity',
      districtId: s.districtId || null,
      lat: s.latitude || null,
      lng: s.longitude || null,
      locationText: displayCase(s.name),
    };
  });

  /** Grid role from voltage: ≥220 kV = transmission backbone, else distribution. */
  readonly roleKind = computed<'transmission' | 'distribution' | ''>(() => {
    const kv = this.data()?.voltageKv;
    if (kv == null) return '';
    return kv >= 220 ? 'transmission' : 'distribution';
  });

  /** Peak-load utilisation (%) where both peak demand and capacity are known. */
  readonly utilisation = computed<number | null>(() => {
    const s = this.data();
    if (!s || s.maxDemandMva == null || !s.capacityMva || s.capacityMva <= 0) return null;
    return Math.round((s.maxDemandMva / s.capacityMva) * 100);
  });

  barWidth(): number { return Math.min(this.utilisation() ?? 0, 100); }

  loadBand(): 'good' | 'mid' | 'high' | 'over' {
    const u = this.utilisation() ?? 0;
    if (u > 100) return 'over';
    if (u >= 90) return 'high';
    if (u >= 70) return 'mid';
    return 'good';
  }

  headroomNote(): string {
    switch (this.loadBand()) {
      case 'over': return this.i18n.t('running over its rated capacity');
      case 'high': return this.i18n.t('heavily loaded, little spare capacity');
      case 'mid':  return this.i18n.t('moderately loaded');
      default:     return this.i18n.t('comfortable spare capacity');
    }
  }

  fmtMva(v: number | undefined | null): string {
    return v == null ? '—' : `${+v.toFixed(v < 10 ? 1 : 0)} MVA`;
  }
}
