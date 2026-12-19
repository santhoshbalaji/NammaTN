import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { RouterLink, RouterLinkActive, type Params, type QueryParamsHandling } from '@angular/router';
import { HlmTabsLink, HlmTabsNav } from '@spartan-ng/helm/tabs';

export interface UiTab {
  /** Stable id; compared with `active` for query-param tabs. */
  key: string;
  /** Translated label. */
  label: string;
  /** Route of the tab (defaults to the current route — a query-param tab). */
  link?: string | readonly unknown[] | null;
  queryParams?: Params | null;
  /** Record count — only when the tabs split one register (see rules). */
  count?: number | null;
  /** Translated tooltip. */
  hint?: string;
  /** Route tabs: current only on an exact URL match (default: the tab's route or any child of it). */
  exact?: boolean;
}

/**
 * `ui-tab-nav` — the one tab style for dashboard pages: helm link tabs
 * (`nav[hlmTabsNav]` + `a[hlmTabsLink]`, real links: crawlable, Back/Forward,
 * `aria-current="page"`), one scrolling row on phones, crimson bar on the
 * hairline. **No icons.** A count shows only when the tabs split one register
 * (e.g. /announcements: Linked view · Commitments · Budget announcements ·
 * Schemes); section tabs (/budget, /industries) have none.
 *
 *   Route tabs:        <ui-tab-nav class="db-tabs" [tabs]="[{ key: 'overview', label, link: '/budget/overview' }, …]" />
 *   Query-param tabs:  <ui-tab-nav class="db-tabs" [tabs]="tabs()" [active]="view()" queryParamsHandling="merge" />
 *
 * With `active` set the tab whose `key` matches is current; otherwise the
 * router decides (`routerLinkActive`, exact path).
 */
@Component({
  selector: 'ui-tab-nav',
  imports: [NgTemplateOutlet, RouterLink, RouterLinkActive, HlmTabsNav, HlmTabsLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ng-template #body let-t>
      <span>{{ t.label }}</span>
      @if (t.count !== undefined && t.count !== null) { <span class="ui-tn-count">{{ t.count }}</span> }
    </ng-template>
    <nav hlmTabsNav variant="line" class="ui-tn" [attr.aria-label]="ariaLabel() || null">
      @for (t of tabs(); track t.key) {
        @if (active() !== null) {
          <!-- Query-param tabs: the key decides. No routerLinkActive here — it
               removes aria-current from links it thinks are inactive. -->
          <a hlmTabsLink class="ui-tn-tab" [routerLink]="t.link ?? []" [queryParams]="t.queryParams ?? null"
            [queryParamsHandling]="queryParamsHandling()" [active]="active() === t.key"
            [attr.aria-current]="active() === t.key ? 'page' : null" [attr.title]="t.hint || null">
            <ng-container [ngTemplateOutlet]="body" [ngTemplateOutletContext]="{ $implicit: t }" />
          </a>
        } @else {
          <a hlmTabsLink class="ui-tn-tab" [routerLink]="t.link ?? []" [queryParams]="t.queryParams ?? null"
            [queryParamsHandling]="queryParamsHandling()" routerLinkActive #rla="routerLinkActive" ariaCurrentWhenActive="page"
            [routerLinkActiveOptions]="t.exact ? EXACT : SUBSET"
            [active]="rla.isActive" [attr.title]="t.hint || null">
            <ng-container [ngTemplateOutlet]="body" [ngTemplateOutletContext]="{ $implicit: t }" />
          </a>
        }
      }
    </nav>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    /* One scrolling row (never wraps at 390px); the hairline is an inset
       shadow so the active bar isn't clipped by the scroll container. */
    .ui-tn {
      width: 100%; gap: var(--ds-space-2xs); padding: 0; flex-wrap: nowrap;
      overflow-x: auto; scrollbar-width: none; box-shadow: inset 0 -1px 0 var(--border-default);
    }
    .ui-tn::-webkit-scrollbar { display: none; }
    .ui-tn-tab {
      flex-shrink: 0; gap: var(--ds-space-xs); padding: var(--ds-space-sm) var(--ds-space-md);
      color: var(--text-secondary); text-decoration: none;
    }
    .ui-tn-tab:hover { color: var(--text-primary); background: var(--surface-hover); }
    .ui-tn-tab[data-active] { color: var(--text-primary); }
    /* Sit the crimson active bar on the hairline (helm puts it 5px below). */
    .ui-tn-tab::after { bottom: 0; }
    .ui-tn-count {
      font-size: var(--ds-text-micro); font-weight: 700; font-variant-numeric: tabular-nums; color: var(--text-muted);
    }
    .ui-tn-tab[data-active] .ui-tn-count { color: var(--text-brand); }
  `],
})
export class TabNavComponent {
  readonly tabs = input.required<readonly UiTab[]>();
  /** Key of the current tab (query-param tabs). Leave unset for route tabs. */
  readonly active = input<string | null>(null);
  readonly ariaLabel = input('');
  readonly queryParamsHandling = input<QueryParamsHandling | null>(null);

  protected readonly EXACT = { exact: true };
  protected readonly SUBSET = { exact: false };

}
