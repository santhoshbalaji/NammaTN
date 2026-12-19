import { ChangeDetectionStrategy, Component, booleanAttribute, inject, input, output } from '@angular/core';
import { HlmPagination, HlmPaginationContent, HlmPaginationItem, HlmPaginationLink } from '@spartan-ng/helm/pagination';
import { I18nService } from '../core/i18n/i18n.service';
import { SelectDirective } from './select.directive';

/**
 * `ui-pager` — the /issues keyset pager on helm pagination: « (first) ·
 * ‹ Prev · "Page n / m" · Next › · » (last, only when the total is known),
 * plus the "Per page" select. For lists that page by offset/limit without a
 * COUNT(*) — `hasMore` drives Next; `lastPage` is optional. (Numbered table
 * paging lives in `ui-data-table`.)
 *
 *   <ui-pager [page]="page()" [hasMore]="hasMore()" [lastPage]="lastPage()"
 *             [pageSize]="pageSize" [pageSizes]="[25, 50, 100]" [busy]="loading()"
 *             [sizeLabel]="i18n.t('Issues per page')"
 *             (first)="firstPage()" (prev)="prevPage()" (next)="nextPage()" (last)="lastPageJump()"
 *             (pageSizeChange)="setPageSize($event)" />
 *
 * Page is 1-based. Labels are translated here ("Prev", "Next", "Page",
 * "First page", "Last page", "Per page", "Pagination").
 */
@Component({
  selector: 'ui-pager',
  imports: [HlmPagination, HlmPaginationContent, HlmPaginationItem, HlmPaginationLink, SelectDirective],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <nav hlmPagination class="ui-pg-nav" [aria-label]="i18n.t('Pagination')">
      <ul hlmPaginationContent class="ui-pg-list">
        <li hlmPaginationItem>
          <button hlmPaginationLink size="default" type="button" class="ui-pg-btn ui-pg-edge"
            [disabled]="page() <= 1 || busy()" [title]="i18n.t('First page')" [attr.aria-label]="i18n.t('First page')"
            (click)="first.emit()">«</button>
        </li>
        <li hlmPaginationItem>
          <button hlmPaginationLink size="default" type="button" class="ui-pg-btn"
            [disabled]="page() <= 1 || busy()" (click)="prev.emit()">‹ {{ i18n.t('Prev') }}</button>
        </li>
        <li hlmPaginationItem>
          <span class="ui-pg-label">{{ i18n.t('Page') }} <strong>{{ page() }}</strong>@if (lastPage(); as lp) {<span class="ui-pg-of"> / {{ lp }}</span>}</span>
        </li>
        <li hlmPaginationItem>
          <button hlmPaginationLink size="default" type="button" class="ui-pg-btn"
            [disabled]="!hasMore() || busy()" (click)="next.emit()">{{ i18n.t('Next') }} ›</button>
        </li>
        @if (lastPage(); as lp) {
          <li hlmPaginationItem>
            <button hlmPaginationLink size="default" type="button" class="ui-pg-btn ui-pg-edge"
              [disabled]="page() >= lp || busy()" [title]="i18n.t('Last page')" [attr.aria-label]="i18n.t('Last page')"
              (click)="last.emit()">»</button>
          </li>
        }
      </ul>
    </nav>
    @if (pageSizes().length) {
      <label class="ui-pg-size">
        <span>{{ i18n.t('Per page') }}</span>
        <select hlmSelect class="ui-pg-select" [attr.aria-label]="sizeLabel() || null"
          (change)="pageSizeChange.emit(+$any($event.target).value)">
          @for (n of pageSizes(); track n) { <option [value]="n" [selected]="n === pageSize()">{{ n }}</option> }
        </select>
      </label>
    }
  `,
  styles: [`
    :host {
      display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap;
    }
    .ui-pg-nav { width: auto; max-width: 100%; min-width: 0; margin: 0; justify-content: flex-start; }
    /* Wraps rather than overflowing the page: the Tamil Prev/Next labels
       (முந்தையது / அடுத்தது) do not fit one 390px row. */
    .ui-pg-list { gap: 0.4rem; flex-wrap: wrap; }
    /* Unlayered: beats the helm pagination-link (button) size/variant utilities. */
    .ui-pg-btn {
      height: auto; min-height: 2.2rem; padding: 0.45rem 0.85rem; gap: 0.25rem;
      border: 1px solid var(--border-strong); border-radius: var(--ds-radius-sm);
      background: var(--surface-card); color: var(--text-primary);
      font-size: var(--ds-text-body); font-weight: 650; line-height: 1.2;
      transition: background-color 0.12s, border-color 0.12s, opacity 0.12s;
    }
    .ui-pg-btn.ui-pg-edge { padding: 0.45rem 0.6rem; font-size: var(--ds-text-section-title); line-height: 1; }
    .ui-pg-btn:hover:not(:disabled) { background: var(--surface-hover); border-color: var(--brand); color: var(--text-primary); }
    .ui-pg-btn:disabled { opacity: 0.4; }
    .ui-pg-label {
      padding: 0 0.35rem; white-space: nowrap;
      font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary);
    }
    .ui-pg-label strong { color: var(--text-primary); font-weight: 700; }
    .ui-pg-of { color: var(--text-muted); font-weight: 600; }
    .ui-pg-size {
      display: inline-flex; align-items: center; gap: var(--ds-space-xs); white-space: nowrap;
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    .ui-pg-select { width: auto; padding-top: 0.35rem; padding-bottom: 0.35rem; }
  `],
})
export class PagerComponent {
  protected readonly i18n = inject(I18nService);
  /** 1-based current page. */
  readonly page = input.required<number>();
  /** Whether a next page exists (keyset paging: last fetch returned a full page). */
  readonly hasMore = input(false, { transform: booleanAttribute });
  /** Highest page when the total is known; shows "/ m" and the » button. */
  readonly lastPage = input<number | null>(null);
  readonly pageSize = input(25);
  /** Page-size choices; empty hides the select. */
  readonly pageSizes = input<readonly number[]>([25, 50, 100]);
  /** Translated accessible name for the page-size select (e.g. "Issues per page"). */
  readonly sizeLabel = input('');
  /** Disable navigation while a page is loading. */
  readonly busy = input(false, { transform: booleanAttribute });
  readonly first = output<void>();
  readonly prev = output<void>();
  readonly next = output<void>();
  readonly last = output<void>();
  readonly pageSizeChange = output<number>();
}
