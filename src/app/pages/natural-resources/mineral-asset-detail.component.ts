import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideMapPin, LucideMegaphone, LucideTriangleAlert } from '@lucide/angular';
import { MetaService } from '../../core/meta/meta.service';
import { isPlaceholderName, mineralAssetMeta } from '../../core/meta/page-meta';
import { PortalAssetsService } from '../../core/portal/portal-assets.service';
import {
  MineralAssetDetail, MineralAssetKind, MineralAssetStatus, MineralType,
} from '../../core/mineral-assets/mineral-asset.models';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent } from '../../ui/async.component';
import { NoticeComponent } from '../../ui/notice.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, distinctParts } from '../../ui/display-text';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { MiningSafetyBannerComponent } from '../../shared/engagement/mining-safety-banner.component';

/** One row in the "Legitimacy at a glance" panel. `ok` = clear in the public
 *  record, `warn` = worth verifying, `unknown` = the record doesn't say. */
interface LegitimacyCheck {
  state: 'ok' | 'warn' | 'unknown';
  title: string;
  detail: string;
}

/**
 * Public detail page for one quarry / lease / DMF work
 * (/natural-resources/assets/:id). Phase-1 "accountability spine": it turns the
 * flat registry row into a checkable record — the lease's validity, a red
 * EXPIRED flag when it runs past its window while still marked active (G12), a
 * now-functional citizen-complaint count (G1), the enforcement/status trace
 * (G6), and a confidential deep-link to report illegal activity here.
 *
 * Two doctrines from the plan are baked in: (1) anti-laundering — a registry
 * entry is never presented as proof of a valid or current lease; (2) "requires
 * inspection, never illegal" — an expired-but-active lease is flagged for
 * verification, not accused. Officer identities never appear in the history.
 */
@Component({
  selector: 'app-mineral-asset-detail',
  imports: [
    RouterLink, MiningSafetyBannerComponent, HlmBadge, HlmButton, AsyncComponent, BreadcrumbComponent, DetailMapComponent, DetailPageComponent,
    DisplayCasePipe, NoticeComponent, PageHeaderComponent, PanelComponent, StatTileComponent, LucideMapPin, LucideMegaphone,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="data() ? '' : i18n.t('Quarry / lease')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Mines & minerals'), link: '/natural-resources' }, { label: data() ? i18n.pick(data()!.name, data()!.nameLocal) : '' }]" />

      <ui-async class="dt-content" [state]="loading() ? 'loading' : error() ? 'error' : 'ready'" skeleton="cards" [skeletonRows]="2" [errorText]="error()">
        @if (data(); as a) {
            <ui-page-header class="dt-head" [title]="i18n.pick(a.name, a.nameLocal) | displayCase" [subtitle]="i18n.lang() === 'ta' ? '' : (a.nameLocal || '')">
              @if (a.districtName) {
                <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ placeLine(a.districtName, a.talukName) }}</span></p>
              }
              <div meta class="dt-badges">
                <span hlmBadge [variant]="statusVariant(a.status)">{{ statusLabel(a.status) }}</span>
                <span hlmBadge variant="outline">{{ kindLabel(a.kind) }}</span>
                @if (a.mineral) { <span hlmBadge variant="outline">{{ mineralLabel(a.mineral) }}</span> }
              </div>
              <!-- Confidential report deep-link (mining-quarrying is a confidential category). -->
              <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report" [queryParams]="reportQueryParams()">
                <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
              </a>
            </ui-page-header>

            <!-- Expired-but-active flag (G12) — inspection trigger, not an accusation. -->
            @if (a.leaseExpired) {
              <ui-notice class="dt-notice" tone="critical" [icon]="icons.alert" [title]="i18n.t('Lease expired — still marked active')">
                {{ i18n.t('This lease’s recorded validity ended') }}@if (a.validTo) { {{ i18n.t('on') }} {{ fmtDate(a.validTo) }} }{{ '' }}, {{ i18n.t('yet its status is still active. This is a signal to verify with the department — not, on its own, proof of illegal mining.') }}
              </ui-notice>
            }

            <!-- Complaint track record. -->
            <div class="dt-kpis" role="group" [attr.aria-label]="i18n.t('Open issues')">
              <ui-stat-tile wrap [tone]="a.openIssues > 0 ? 'pending' : 'default'" [value]="a.openIssues" [label]="i18n.t('Open issues')" />
              <ui-stat-tile wrap tone="resolved" [value]="a.resolvedIssues" [label]="i18n.t('Resolved')" />
              <ui-stat-tile wrap [value]="a.validTo ? fmtDate(a.validTo) : '—'" [label]="i18n.t('Valid until')" />
            </div>

            <div class="dt-body">
            <div class="dt-main">

            <!-- Legitimacy at a glance — every row is a "verify with the department"
                 flag, never a finding of illegality (plan doctrines §05). -->
            @if (legitimacy(); as lg) {
              <ui-panel [title]="i18n.t('Legitimacy at a glance')" [level]="2"
                [description]="i18n.t('What the public record shows — points to check with the department, not findings of illegality.')">
                @if (lg.toVerify > 0) {
                  <span actions hlmBadge variant="pending">{{ lg.toVerify }} {{ i18n.t('to verify') }}</span>
                } @else {
                  <span actions hlmBadge variant="resolved">{{ i18n.t('Nothing flagged') }}</span>
                }
                <ul class="ma-legit">
                  @for (c of lg.checks; track c.title) {
                    <li [attr.data-state]="c.state">
                      <span class="ma-legit-ic" aria-hidden="true">{{ c.state === 'ok' ? '✓' : c.state === 'warn' ? '!' : '?' }}</span>
                      <span class="ma-legit-body"><b>{{ c.title }}</b><span>{{ c.detail }}</span></span>
                    </li>
                  }
                </ul>
              </ui-panel>
            }

            <!-- Validity window + provenance (anti-laundering doctrine). -->
            <ui-panel [title]="i18n.t('Lease validity')" [level]="2">
              @if (a.validFrom || a.validTo) {
                <p class="ma-line">
                  @if (a.validFrom) { {{ i18n.t('Valid from') }} <strong>{{ fmtDate(a.validFrom) }}</strong> }
                  @if (a.validTo) { {{ i18n.t('until') }} <strong>{{ fmtDate(a.validTo) }}</strong> }
                </p>
              } @else {
                <p class="ma-muted">{{ i18n.t('No validity dates are on record for this asset yet.') }}</p>
              }
              @if (a.lesseeMasked) { <p class="ma-muted">{{ i18n.t('Lessee') }}: {{ a.lesseeMasked }}</p> }
              <ui-notice tone="muted">
                {{ i18n.t('Details come from public records') }}@if (asOfYear(); as yr) {  ({{ i18n.t('as of') }} {{ yr }}) }{{ '' }}. {{ i18n.t('An entry here is not proof of a valid or current lease, and coordinates are approximate.') }}
              </ui-notice>
            </ui-panel>

            <!-- Enforcement / status trace (G6). Officer identity never shown. -->
            <ui-panel [title]="i18n.t('Status & enforcement history')" [level]="2">
              @if (a.statusHistory && a.statusHistory.length > 0) {
                <ol class="ma-history">
                  @for (h of a.statusHistory; track h.changedAt + h.newStatus) {
                    <li>
                      <span class="ma-hist-tr">
                        <span hlmBadge [variant]="statusVariant(h.oldStatus)">{{ statusLabel(h.oldStatus) }}</span>
                        <span aria-hidden="true">→</span>
                        <span hlmBadge [variant]="statusVariant(h.newStatus)">{{ statusLabel(h.newStatus) }}</span>
                      </span>
                      <span class="ma-muted">{{ fmtDate(h.changedAt) }}@if (h.reason) { — {{ h.reason }} }</span>
                    </li>
                  }
                </ol>
              } @else {
                <p class="ma-muted">{{ i18n.t('No status changes have been recorded yet.') }}</p>
              }
            </ui-panel>

            <app-mining-safety-banner />
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Location')">
              <ui-panel [title]="i18n.t('Location')" [level]="2">
                <ui-detail-map [lat]="a.latitude" [lng]="a.longitude" [title]="i18n.pick(a.name, a.nameLocal)" [district]="a.districtName"
                  [emptyText]="i18n.t('Location not yet on record.')" />
              </ui-panel>
              <!-- Owning + related departments (X1 interlink). -->
            <ui-panel [title]="i18n.t('Accountable department')" [level]="2">
              <p class="ma-line">{{ i18n.t('Owned by') }} <strong>{{ a.ownerDepartmentName || i18n.t('Natural Resources') }}</strong></p>
              @if (a.relatedDepartments.length > 0) {
                <ul class="ma-depts">
                  @for (r of a.relatedDepartments; track r.departmentSlug + '-' + r.relation) {
                    <li><span hlmBadge variant="civic">{{ relationLabel(r.relation) }}</span>{{ r.departmentName }}</li>
                  }
                </ul>
              }
            </ui-panel>

            </aside>
            </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .ma-muted { margin: 0; color: var(--text-secondary); font-size: var(--ds-text-meta); }
    .ma-line { margin: 0; font-size: var(--ds-text-body); color: var(--text-primary); }
    .ma-legit { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ma-legit li { display: flex; gap: var(--ds-space-sm); align-items: flex-start; padding: var(--ds-space-xs) var(--ds-space-sm); border-radius: var(--ds-radius-md); background: var(--surface-muted); }
    .ma-legit li[data-state='warn'] { background: var(--status-pending-bg); }
    .ma-legit li[data-state='ok'] { background: var(--status-resolved-bg); }
    .ma-legit-ic { display: inline-grid; place-items: center; flex: none; width: 1.4rem; height: 1.4rem; border-radius: var(--ds-radius-pill); font-weight: 800; font-size: var(--ds-text-meta); background: var(--surface-card); color: var(--text-muted); border: 1px solid var(--border-default); }
    .ma-legit li[data-state='warn'] .ma-legit-ic { color: var(--status-pending-fg); border-color: var(--status-pending-border); }
    .ma-legit li[data-state='ok'] .ma-legit-ic { color: var(--status-resolved-fg); border-color: var(--status-resolved-border); }
    .ma-legit-body { display: flex; flex-direction: column; gap: 0.1rem; font-size: var(--ds-text-label); color: var(--text-secondary); }
    .ma-legit-body b { color: var(--text-primary); }
    .ma-depts { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .ma-depts li { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); }
    .ma-history { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ma-history li { display: flex; flex-direction: column; gap: var(--ds-space-2xs); padding-bottom: var(--ds-space-xs); border-bottom: 1px solid var(--border-soft); }
    .ma-history li:last-child { border-bottom: 0; }
    .ma-hist-tr { display: inline-flex; align-items: center; gap: var(--ds-space-xs); }
  `],
})
export class MineralAssetDetailComponent implements OnInit {
  private readonly assetsApi = inject(PortalAssetsService);
  private readonly route = inject(ActivatedRoute);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly meta = inject(MetaService);
  readonly i18n = injectDetailI18n();
  readonly icons = { alert: LucideTriangleAlert };

  readonly data = signal<MineralAssetDetail | null>(null);
  readonly loading = signal(true);
  readonly error = signal('');

  /** Confidential deep-link, pre-scoped to this quarry and its district so the
   *  report attaches to the asset (explicit id — no proximity guesswork). */
  readonly reportQueryParams = computed(() => {
    const a = this.data();
    if (!a) return { category: 'mining-quarrying' };
    return a.districtId
      ? { category: 'mining-quarrying', mineralAssetId: a.id, districtId: a.districtId }
      : { category: 'mining-quarrying', mineralAssetId: a.id };
  });

  /**
   * The checks the public record can answer today, entirely from the loaded
   * detail (no external feed): operating status, validity dates, record
   * freshness, and open complaints. Every non-ok row is framed as "verify",
   * never an accusation (plan doctrines §05).
   */
  readonly legitimacy = computed<{ checks: LegitimacyCheck[]; toVerify: number } | null>(() => {
    const a = this.data();
    if (!a) return null;
    const t = (s: string) => this.i18n.t(s);
    const checks: LegitimacyCheck[] = [];

    // 1. Operating status — and whether it contradicts the dates.
    if (a.status === 'suspended') {
      checks.push({ state: 'warn', title: t('Suspended by the department'), detail: t('Operations should be halted — worth verifying on the ground.') });
    } else if (a.status === 'active' && a.leaseExpired) {
      checks.push({ state: 'warn', title: t('Still marked active despite an expired lease'), detail: t('The status has not been updated to match the recorded dates.') });
    } else if (a.status === 'expired') {
      checks.push({ state: 'warn', title: t('Recorded as an expired lease'), detail: t('No longer a valid lease in the public register.') });
    } else {
      checks.push({ state: 'ok', title: t('Currently marked active'), detail: t('The register lists this as an operating lease.') });
    }

    // 2. Validity dates on record.
    if (!a.validFrom && !a.validTo) {
      checks.push({ state: 'unknown', title: t('No validity dates on record'), detail: t('The register does not show when this lease begins or ends.') });
    } else if (a.validTo && this.isPast(a.validTo)) {
      checks.push({ state: 'warn', title: t('Past its recorded end date'), detail: `${t('Validity ended on')} ${this.fmtDate(a.validTo)}.` });
    } else if (a.validTo) {
      checks.push({ state: 'ok', title: t('Within its recorded validity period'), detail: `${t('Valid until')} ${this.fmtDate(a.validTo)}.` });
    } else {
      checks.push({ state: 'unknown', title: t('No end date on record'), detail: t('The register shows a start date but no expiry.') });
    }

    // 3. Record freshness — DSR-vintage rows are legally stale (SC, 2025).
    const yr = this.asOfYearNum();
    if (yr == null) {
      checks.push({ state: 'unknown', title: t('Record date not known'), detail: t('No “as of” date is attached to this record.') });
    } else if (this.currentYear() - yr > 5) {
      checks.push({ state: 'warn', title: t('The record may be out of date'), detail: `${t('Sourced in')} ${yr}. ${t('A valid survey report must be refreshed every 5 years (Supreme Court, 2025).')}` });
    } else {
      checks.push({ state: 'ok', title: t('Record is reasonably current'), detail: `${t('As of')} ${yr}.` });
    }

    // 4. Citizen complaints.
    if (a.openIssues > 0) {
      checks.push({ state: 'warn', title: `${a.openIssues} ${t('open citizen complaints here')}`, detail: t('Filed confidentially and not yet resolved.') });
    } else {
      checks.push({ state: 'ok', title: t('No open complaints'), detail: t('No unresolved citizen reports are attached right now.') });
    }

    return { checks, toVerify: checks.filter((c) => c.state !== 'ok').length };
  });

  ngOnInit(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    if (!id) {
      this.error.set(this.i18n.t('This quarry or lease was not found.'));
      this.loading.set(false);
      this.meta.noindex();
      return;
    }
    this.assetsApi.mineralAssetDetail(id).subscribe({
      next: (d) => {
        this.data.set(d);
        this.loading.set(false);
        if (isPlaceholderName(d.name)) this.meta.noindex();
        this.meta.set(mineralAssetMeta(d, this.i18n));
        this.cdr.markForCheck();
      },
      error: (e: { status?: number }) => {
        this.error.set(this.i18n.t(e?.status === 404 ? 'This quarry or lease was not found.' : 'Could not load this mineral asset.'));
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

  kindLabel(k: MineralAssetKind): string {
    return this.i18n.t(k === 'quarry' ? 'Quarry' : k === 'lease' ? 'Lease' : 'DMF work');
  }

  mineralLabel(m: MineralType): string {
    const labels: Record<MineralType, string> = {
      river_sand: 'River sand',
      rough_stone: 'Rough stone',
      gravel: 'Gravel',
      limestone: 'Limestone',
      granite: 'Granite',
      other: 'Other',
    };
    return this.i18n.t(labels[m]);
  }

  statusLabel(s: MineralAssetStatus): string {
    return this.i18n.t(s === 'active' ? 'Active' : s === 'expired' ? 'Expired' : 'Suspended');
  }

  statusVariant(s: MineralAssetStatus): BadgeVariants['variant'] {
    return s === 'active' ? 'verified' : s === 'suspended' ? 'critical' : 'pending';
  }

  /** Chip prefix for a non-owner department relation — mirrors the wording used
   *  on the /natural-resources page so both sides of the interlink read alike. */
  relationLabel(relation: string): string {
    if (relation === 'regulator') return this.i18n.t('Regulated by');
    if (relation === 'stakeholder') return `${this.i18n.t('Stakeholder')}:`;
    return relation;
  }

  fmtDate(iso?: string): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (isNaN(d.getTime())) return '';
    return d.toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' });
  }

  /** Just the year of the source vintage — the visible staleness stamp. */
  asOfYear(): string {
    const iso = this.data()?.asOf;
    if (!iso) return '';
    const d = new Date(iso);
    return isNaN(d.getTime()) ? '' : String(d.getFullYear());
  }

  /** as_of year as a number (or null) — used by the legitimacy freshness check. */
  private asOfYearNum(): number | null {
    const iso = this.data()?.asOf;
    if (!iso) return null;
    const d = new Date(iso);
    return isNaN(d.getTime()) ? null : d.getFullYear();
  }

  private currentYear(): number {
    return new Date().getFullYear();
  }

  /** Whether an ISO date is strictly before today. */
  private isPast(iso: string): boolean {
    const d = new Date(iso);
    return !isNaN(d.getTime()) && d.getTime() < Date.now();
  }
}
