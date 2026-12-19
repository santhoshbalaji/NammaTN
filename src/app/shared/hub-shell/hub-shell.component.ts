import { Component, inject, input, ChangeDetectionStrategy } from '@angular/core';
import { LucideDynamicIcon } from '@lucide/angular';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { HlmTabsLink, HlmTabsNav } from '@spartan-ng/helm/tabs';
import { I18nService } from '../../core/i18n/i18n.service';
import { PageHeaderComponent } from '../../ui/page-header.component';

/** One tab in a hub's tab bar. `icon` is a kebab-case Lucide icon name the host
 *  page must register via `provideLucideIcons(...)`. Tabs sharing a `group` sit
 *  together; a divider is rendered whenever the group changes. */
export interface HubTab {
  link: string;
  label: string;
  icon: string;
  group?: string;
}

/**
 * Shared shell for the two top-level "hub" pages (Government · Tamil Nadu):
 * the standard `ui-page-header` (the /issues look: title, Tamil tagline, lead
 * line), a helm tabs nav of router links (crimson text + bar on the active
 * tab, optional group dividers) and a child <router-outlet> for the tab page.
 */
@Component({
  selector: 'app-hub-shell',
  standalone: true,
  imports: [RouterLink, RouterLinkActive, RouterOutlet, LucideDynamicIcon, HlmTabsNav, HlmTabsLink, PageHeaderComponent],
  template: `
    <div class="hub">
      <ui-page-header class="hub__head" [bordered]="false"
        [eyebrow]="i18n.t(eyebrow())" [title]="i18n.t(title())" [subtitle]="i18n.lang() === 'ta' ? '' : eyebrowTa()" [description]="i18n.t(sub())" />
      <nav hlmTabsNav variant="line" class="hub-tabs" [attr.aria-label]="i18n.t(eyebrow()) + ' — ' + i18n.t('sections')">
        @for (t of tabs(); track t.link; let i = $index) {
          @if (i > 0 && t.group !== tabs()[i - 1].group) {
            <span class="hub-tab-sep" aria-hidden="true"></span>
          }
          <a hlmTabsLink class="hub-tab" [routerLink]="t.link" routerLinkActive #rla="routerLinkActive"
            [active]="rla.isActive" ariaCurrentWhenActive="page">
            <svg [lucideIcon]="t.icon" class="hub-tab-icon" aria-hidden="true"></svg><span>{{ i18n.t(t.label) }}</span>
          </a>
        }
      </nav>

      <div class="hub__body">
        <router-outlet />
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    :host { display: block; }
    /* The shell sits inside the app's padded content area: the header and the
       tab bar share its left edge (no double gutter). */
    .hub__head { padding: 0 0 var(--ds-space-sm); }
    /* One scrolling row (never wraps at 390px); the hairline is an inset
       shadow so the active bar isn't clipped by the scroll container. */
    .hub-tabs {
      width: 100%; gap: var(--ds-space-2xs); padding: 0; flex-wrap: nowrap;
      overflow-x: auto; scrollbar-width: none;
      box-shadow: inset 0 -1px 0 var(--border-default);
    }
    .hub-tabs::-webkit-scrollbar { display: none; }
    .hub-tab {
      gap: var(--ds-space-xs); padding: var(--ds-space-sm) var(--ds-space-md);
      color: var(--text-secondary); text-decoration: none;
    }
    .hub-tab:hover { color: var(--text-primary); background: var(--surface-hover); }
    /* Sit the crimson active bar on the hairline (helm puts it 5px below). */
    .hub-tab { flex-shrink: 0; }
    .hub-tab::after { bottom: 0; }
    .hub-tab-icon { width: 1rem; height: 1rem; flex-shrink: 0; }
    .hub-tab-sep { width: 1px; height: 1.25rem; margin: 0 var(--ds-space-2xs); background: var(--border-default); flex-shrink: 0; }
    .hub__body { padding-top: var(--ds-space-lg); }
  `]
})
export class HubShellComponent {
  readonly i18n = inject(I18nService);

  eyebrow = input.required<string>();
  /** Tamil tagline under the title (the /issues "குரல் கொடுங்கள்" line); hidden in
   *  Tamil mode, where the translated eyebrow already says it. */
  eyebrowTa = input<string>('');
  title = input.required<string>();
  sub = input.required<string>();
  tabs = input.required<HubTab[]>();
}
