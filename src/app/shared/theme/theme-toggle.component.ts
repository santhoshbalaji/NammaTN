import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { LucideMonitor, LucideMoon, LucideSun, LucideDynamicIcon } from '@lucide/angular';
import { ThemeService } from '../../core/theme/theme.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { UiBtn } from '../../ui/ui-btn.directive';

/**
 * Single control that cycles theme light → dark → system → light.
 *
 * Used in the shell sidebar footer and the landing nav. The icon reflects the
 * current preference (sun / moon / monitor); the accessible label announces
 * both the current state and what activating it will switch to, so screen-reader
 * and keyboard users aren't guessing what the button does.
 *
 * `variant="nav"` gives the outline button the nav's stronger border (landing
 * and portal top bars); the default suits the sidebar footer rows.
 */
@Component({
  selector: 'app-theme-toggle',
  imports: [LucideDynamicIcon, UiBtn],
  changeDetection: ChangeDetectionStrategy.OnPush,
  // `uiBtn`, not `hlmBtn`: this sits in the always-loaded shell, and hlmBtn
  // would pull tailwind-merge into the initial bundle (see ui-btn.directive.ts).
  template: `
    <button
      uiBtn
      variant="outline"
      [size]="showLabel() ? 'sm' : 'icon'"
      type="button"
      [class.tt-nav]="variant() === 'nav'"
      (click)="theme.cycle()"
      [attr.aria-label]="label()"
      [title]="label()"
    >
      <svg [lucideIcon]="icon()" class="h-4 w-4" aria-hidden="true"></svg>
      @if (showLabel()) {
        <span>{{ stateLabel() }}</span>
      }
    </button>
  `,
  styles: [
    `
      :host { display: contents; }
      /* Landing / portal nav: the nav's stronger hairline. */
      .tt-nav { border-color: var(--border-strong); }
    `,
  ],
})
export class ThemeToggleComponent {
  readonly theme = inject(ThemeService);
  private readonly i18n = inject(I18nService);

  /** Visual style hook; defaults to the sidebar footer treatment. */
  readonly variant = input<'sidebar' | 'nav'>('sidebar');
  /** Whether to render the text label beside the icon (sidebar) or icon-only (nav). */
  readonly showLabel = input(true);

  private readonly icons = { sun: LucideSun, moon: LucideMoon, monitor: LucideMonitor };

  readonly icon = computed(() => {
    switch (this.theme.pref()) {
      case 'light':
        return this.icons.sun;
      case 'dark':
        return this.icons.moon;
      default:
        return this.icons.monitor;
    }
  });

  /** Short word for the current preference (used in the visible label). */
  readonly stateLabel = computed(() => {
    switch (this.theme.pref()) {
      case 'light':
        return this.i18n.t('Light');
      case 'dark':
        return this.i18n.t('Dark');
      default:
        return this.i18n.t('System');
    }
  });

  /** Full accessible label: current state + what a click switches to. */
  readonly label = computed(() => {
    const next =
      this.theme.pref() === 'light'
        ? this.i18n.t('Dark')
        : this.theme.pref() === 'dark'
          ? this.i18n.t('System')
          : this.i18n.t('Light');
    return `${this.i18n.t('Theme')}: ${this.stateLabel()}. ${this.i18n.t('Switch to')} ${next}.`;
  });
}
