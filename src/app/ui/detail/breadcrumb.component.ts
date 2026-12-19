import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import type { Params } from '@angular/router';
import { HlmBreadcrumbImports } from '@spartan-ng/helm/breadcrumb';
import { displayCase } from '../display-text';
import { injectDetailI18n } from './detail.i18n';

export interface Crumb {
  /** Translated label. */
  label: string;
  /** In-app route; leave unset on the last crumb (the current page). */
  link?: string | readonly unknown[] | null;
  queryParams?: Params | null;
}

/**
 * `ui-breadcrumb` — the one way back from a detail page: hub › (section ›)
 * record, on helm breadcrumb (`nav[aria-label=Breadcrumb]`, `ol`, the last
 * item `aria-current="page"`). Labels go through `displayCase`, so an
 * ALL-CAPS record name reads the same in the trail as in the title. Items
 * without a `link` render as plain text; the last item is always the page.
 *
 *   <ui-breadcrumb [items]="[{ label: i18n.t('Hospitals'), link: '/hospitals' }, { label: d.name }]" />
 *
 * While the record loads, pass only the hub crumbs — the trail grows when the
 * name arrives (no "Loading…" crumb).
 */
@Component({
  selector: 'ui-breadcrumb',
  imports: [HlmBreadcrumbImports],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'ui-breadcrumb' },
  template: `
    <nav hlmBreadcrumb [aria-label]="i18n.t('Breadcrumb')">
      <ol hlmBreadcrumbList>
        @for (c of crumbs(); track $index; let last = $last) {
          <li hlmBreadcrumbItem>
            @if (last) {
              <span hlmBreadcrumbPage>{{ c.label }}</span>
            } @else if (!c.link) {
              <span class="ui-bc-plain">{{ c.label }}</span>
            } @else {
              <a hlmBreadcrumbLink [link]="c.link" [queryParams]="c.queryParams ?? null">{{ c.label }}</a>
            }
          </li>
          @if (!last) { <li hlmBreadcrumbSeparator></li> }
        }
      </ol>
    </nav>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    /* A non-link middle crumb reads as muted text, not as the current page. */
    .ui-bc-plain { color: inherit; }
  `],
})
export class BreadcrumbComponent {
  protected readonly i18n = injectDetailI18n();
  readonly items = input.required<readonly Crumb[]>();
  protected readonly crumbs = computed(() =>
    this.items().filter((c) => !!c.label).map((c) => ({ ...c, label: displayCase(c.label) })));
}
