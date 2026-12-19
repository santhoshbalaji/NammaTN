import { Component, inject, input, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideMegaphone } from '@lucide/angular';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * The canonical "Report an issue" call-to-action — the app's single most
 * important action, previously hand-rolled in four colors and three label
 * spellings across pages (and translated on some, English-only on others).
 *
 * The primary (red) button look — the same fill as `hlmBtn`/`uiBtn` default and
 * the detail pages' "Report an issue here" — label routed through i18n. `districtId` threads
 * the page's location context into the report form's deep-link prefill.
 * The shell sidebar CTA uses the same primary fill (owner, 2026-11-16).
 */
@Component({
  selector: 'app-report-cta',
  imports: [RouterLink, LucideMegaphone],
  template: `
    <a
      class="report-cta"
      [class.report-cta--block]="fullWidth()"
      routerLink="/report"
      [queryParams]="districtId() ? { districtId: districtId() } : null"
    >
      <svg lucideMegaphone class="h-4 w-4"></svg>
      {{ label() || i18n.t('Report an issue') }}
    </a>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .report-cta {
      display: inline-flex; align-items: center; gap: 0.45rem; white-space: nowrap;
      background: var(--primary); color: var(--primary-foreground); text-decoration: none;
      font-weight: 600; font-size: 0.9rem; padding: 0.6rem 1.1rem; border-radius: 0.7rem;
      transition: var(--transition-colors);
    }
    .report-cta:hover { background: var(--brand-fill-hover); }
    .report-cta--block { display: flex; justify-content: center; width: 100%; }
  `]
})
export class ReportCtaComponent {
  readonly i18n = inject(I18nService);
  /** Optional label override (e.g. "Report an issue here" on district pages). */
  readonly label = input('');
  /** Pre-fills the report form's district via the ?districtId= deep link. */
  readonly districtId = input<number | null>(null);
  readonly fullWidth = input(false);
}
