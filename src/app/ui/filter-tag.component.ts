import { ChangeDetectionStrategy, Component, booleanAttribute, inject, input, output } from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { RouterLink } from '@angular/router';
import { LucideDynamicIcon, LucideX, type LucideIconInput } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { I18nService } from '../core/i18n/i18n.service';

export type FilterTagTone = 'default' | 'locked' | 'link';

/**
 * `ui-filter-tag` — one applied-filter chip of the /issues "active filters"
 * row, on helm badge + button: hairline pill (border-strong), 0.78rem/600,
 * optional leading icon, and a round remove button (helm ghost icon button)
 * that emits `remove`. Project the (translated) label.
 *
 *   <ui-filter-tag [icon]="'map-pin'" (remove)="clearDistrict()">{{ name }}</ui-filter-tag>
 *   <ui-filter-tag tone="locked" [icon]="'map-pin'"><strong>{{ seat }}</strong></ui-filter-tag>
 *   <ui-filter-tag tone="link" [link]="['/issues', 42]">{{ i18n.t('Open report') }} #42 →</ui-filter-tag>
 *
 * - `default` — removable (set `removable="false"` for a static tag).
 * - `locked` — a fixed scope (brand tint, no remove), e.g. the constituency-portal seat.
 * - `link` — the tag is a router link (crimson text), e.g. "Open report #42".
 * `accent` (a token reference such as a status colour) tints the border.
 * The remove button's accessible name defaults to the translated "Remove".
 */
@Component({
  selector: 'ui-filter-tag',
  imports: [NgTemplateOutlet, HlmBadge, HlmButton, RouterLink, LucideDynamicIcon, LucideX],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ng-template #body>
      @if (icon()) { <svg [lucideIcon]="icon()!" class="ui-ft-icon" aria-hidden="true"></svg> }
      <ng-content />
    </ng-template>
    @if (tone() === 'link' && link()) {
      <a hlmBadge variant="outline" class="ui-ft" data-tone="link" [routerLink]="link()" [style.border-color]="accent() || null">
        <ng-container [ngTemplateOutlet]="body" />
      </a>
    } @else {
      <span hlmBadge variant="outline" class="ui-ft" [attr.data-tone]="tone()" [class.ui-ft--x]="showRemove()"
        [style.border-color]="accent() || null">
        <ng-container [ngTemplateOutlet]="body" />
        @if (showRemove()) {
          <button hlmBtn variant="ghost" size="icon-xs" type="button" class="ui-ft-x"
            [attr.aria-label]="removeLabel() || i18n.t('Remove')" (click)="remove.emit()">
            <svg lucideX class="ui-ft-x-icon" aria-hidden="true"></svg>
          </button>
        }
      </span>
    }
  `,
  styles: [`
    :host { display: inline-flex; min-width: 0; }
    /* Unlayered: beats the helm badge's h-5 / px-2.5 / micro-type utilities. */
    .ui-ft {
      display: inline-flex; align-items: center; gap: 0.3rem; height: auto; width: auto; max-width: 100%;
      padding: 0.22rem 0.6rem; overflow: visible;
      background: var(--surface-card); border: 1px solid var(--border-strong); border-radius: var(--ds-radius-pill);
      font-size: var(--ds-text-meta); font-weight: 600; line-height: var(--ds-text-meta-leading);
      color: var(--text-secondary); text-decoration: none; white-space: nowrap;
    }
    .ui-ft--x, .ui-ft[data-tone='link'] { padding-right: 0.3rem; }
    .ui-ft ::ng-deep strong { font-weight: 700; }
    .ui-ft-icon { width: 0.75rem; height: 0.75rem; flex-shrink: 0; color: var(--text-secondary); }
    .ui-ft[data-tone='locked'] { color: var(--text-brand); background: var(--brand-soft); border-color: var(--brand-fill); }
    .ui-ft[data-tone='locked'] .ui-ft-icon { color: var(--text-brand); }
    .ui-ft[data-tone='link'] { color: var(--brand); font-weight: 700; border-color: var(--border-brand); }
    .ui-ft[data-tone='link']:hover { background: var(--surface-hover); }
    .ui-ft[data-tone='link']:focus-visible { outline: none; box-shadow: var(--focus-ring); }
    .ui-ft-x {
      width: 1.125rem; height: 1.125rem; min-width: 0; padding: 0; border-radius: var(--ds-radius-pill);
      background: var(--surface-muted); color: var(--text-secondary);
    }
    .ui-ft-x:hover { background: var(--surface-hover); color: var(--text-primary); }
    .ui-ft-x-icon { width: 0.75rem; height: 0.75rem; }
  `],
})
export class FilterTagComponent {
  protected readonly i18n = inject(I18nService);
  readonly tone = input<FilterTagTone>('default');
  readonly icon = input<LucideIconInput | null>(null);
  /** Border tint as a token reference, e.g. `var(--status-pending-fg)`. */
  readonly accent = input<string | null>(null);
  /** Router link for `tone="link"`. */
  readonly link = input<string | readonly unknown[] | null>(null);
  /** Show the remove button (default tone only). */
  readonly removable = input(true, { transform: booleanAttribute });
  /** Translated accessible name for the remove button (default "Remove"). */
  readonly removeLabel = input('');
  readonly remove = output<void>();

  protected showRemove(): boolean {
    return this.tone() === 'default' && this.removable();
  }
}
