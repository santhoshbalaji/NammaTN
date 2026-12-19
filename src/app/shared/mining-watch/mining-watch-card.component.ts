import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucidePickaxe, LucideChevronRight } from '@lucide/angular';
import { I18nService } from '../../core/i18n/i18n.service';
import { PortalAssetsService, MineralAssetPoint } from '../../core/portal/portal-assets.service';

/**
 * Compact "Mining watch" discovery card — cross-surfaces the mines & minerals
 * accountability snapshot (mapped quarries, expired-but-active leases, and those
 * with open complaints) onto higher-traffic surfaces like the home bento, with a
 * link into the public quarry map. Self-fetches from the same public points feed
 * the /natural-resources map uses; hides itself when nothing is mapped. Zoneless
 * (signal-driven), token-styled, no external feed.
 */
@Component({
  selector: 'app-mining-watch-card',
  standalone: true,
  imports: [RouterLink, LucidePickaxe, LucideChevronRight],
  template: `
    @if (mapped() > 0) {
      <a class="mw" routerLink="/natural-resources">
        <div class="mw-head">
          <span class="mw-ic"><svg lucidePickaxe class="h-4 w-4" aria-hidden="true"></svg></span>
          <span class="mw-title">{{ i18n.t('Mining watch') }}</span>
          @if (flagged() > 0) {
            <span class="mw-pill">{{ flagged() }} {{ i18n.t('to check') }}</span>
          }
          <svg lucideChevronRight class="h-4 w-4 mw-arw" aria-hidden="true"></svg>
        </div>
        <p class="mw-sub">{{ i18n.t('Quarries & mineral leases across Tamil Nadu — see what’s legal, expired or reported.') }}</p>
        <div class="mw-stats">
          <span class="mw-stat"><b>{{ mapped() }}</b> {{ i18n.t('Mapped') }}</span>
          @if (expired() > 0) {
            <span class="mw-stat mw-stat--warn"><span class="mw-dot mw-dot--warn"></span><b>{{ expired() }}</b> {{ i18n.t('Expired') }}</span>
          }
          @if (complaints() > 0) {
            <span class="mw-stat mw-stat--bad"><span class="mw-dot mw-dot--bad"></span><b>{{ complaints() }}</b> {{ i18n.t('With complaints') }}</span>
          }
        </div>
      </a>
    }
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
    :host { display: block; }
    .mw {
      display: flex; flex-direction: column; gap: 0.55rem; text-decoration: none;
      background: var(--surface-card); border: 1px solid var(--border-default);
      border-radius: 1rem; padding: 1rem 1.1rem; box-shadow: var(--shadow-xs);
      transition: border-color 0.12s;
    }
    .mw:hover { border-color: var(--brand); }
    .mw-head { display: flex; align-items: center; gap: 0.5rem; }
    .mw-ic { display: grid; place-items: center; width: 1.6rem; height: 1.6rem; border-radius: 0.5rem; background: var(--brand-soft); color: var(--brand); flex: none; }
    .mw-title { font-size: 0.92rem; font-weight: 800; letter-spacing: -0.01em; color: var(--text-primary); }
    .mw-pill { font-size: 0.68rem; font-weight: 700; color: var(--status-pending-fg); background: var(--status-pending-bg); border: 1px solid var(--status-pending-border); border-radius: 999px; padding: 0.1rem 0.5rem; white-space: nowrap; }
    .mw-arw { margin-left: auto; color: var(--text-muted); flex: none; }
    .mw-sub { margin: 0; font-size: 0.8rem; color: var(--text-secondary); line-height: 1.4; }
    .mw-stats { display: flex; flex-wrap: wrap; gap: 0.4rem 0.9rem; }
    .mw-stat { display: inline-flex; align-items: center; gap: 0.3rem; font-size: 0.78rem; color: var(--text-secondary); font-variant-numeric: tabular-nums; }
    .mw-stat b { color: var(--text-primary); font-weight: 800; }
    .mw-stat--warn b { color: var(--status-pending-fg); }
    .mw-stat--bad b { color: var(--status-critical-fg); }
    .mw-dot { width: 0.55rem; height: 0.55rem; border-radius: 50%; }
    .mw-dot--warn { background: var(--status-pending-fg); }
    .mw-dot--bad { background: var(--status-critical-fg); }
    `,
  ],
})
export class MiningWatchCardComponent implements OnInit {
  private readonly assets = inject(PortalAssetsService);
  readonly i18n = inject(I18nService);

  private readonly points = signal<MineralAssetPoint[]>([]);

  readonly mapped = computed(() => this.points().length);
  readonly expired = computed(() => this.points().filter((p) => p.status === 'expired' || p.leaseExpired).length);
  readonly complaints = computed(() => this.points().filter((p) => p.openIssues > 0).length);
  /** Distinct quarries worth a look — anything not plainly active-and-clear. */
  readonly flagged = computed(
    () => this.points().filter((p) => p.status !== 'active' || p.leaseExpired || p.openIssues > 0).length,
  );

  ngOnInit(): void {
    this.assets.mineralAssetPoints().subscribe({
      next: (p) => this.points.set(p),
      error: () => {},
    });
  }
}
