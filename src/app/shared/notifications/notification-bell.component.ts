import { ChangeDetectionStrategy, Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { LucideBell } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmPopoverImports } from '@spartan-ng/helm/popover';
import { NotificationService } from '../../core/notifications/notification.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { NotificationPanelComponent } from './notification-panel.component';

/**
 * The shell's notification bell: an outline icon button with the unread
 * badge, opening the latest notifications in a helm popover (CDK overlay —
 * focus moves in, Escape / outside click close, it flips above the trigger
 * when there is no room below, e.g. at the foot of the sidebar).
 *
 * The shell renders this inside `@defer`, so the popover + tailwind-merge code
 * never lands in the initial bundle; its `@placeholder` is the same button
 * drawn with the light `uiBtn`, so the swap is invisible.
 */
@Component({
  selector: 'app-notification-bell',
  imports: [HlmButton, HlmPopoverImports, NotificationPanelComponent, LucideBell],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <hlm-popover [state]="state()" (stateChanged)="state.set($event)" [align]="align()" sideOffset="6">
      <button
        hlmBtn
        hlmPopoverTrigger
        variant="outline"
        size="icon"
        type="button"
        class="bell"
        [attr.aria-label]="label()"
      >
        <svg lucideBell [class]="iconClass()" aria-hidden="true"></svg>
        @if (badge()) {
          <span class="bell-badge" aria-hidden="true">{{ badge() }}</span>
        }
      </button>
      <hlm-popover-content *hlmPopoverPortal="let ctx" class="w-auto gap-0 overflow-hidden p-0">
        <app-notification-panel (close)="state.set('closed')" />
      </hlm-popover-content>
    </hlm-popover>
  `,
  styles: [
    `
      :host { display: inline-flex; }
      .bell { position: relative; color: var(--brand); }
      .bell-badge {
        position: absolute; top: -0.25rem; right: -0.25rem; min-width: 1.05rem; height: 1.05rem;
        padding: 0 0.25rem; border-radius: 999px; background: var(--status-critical-fg); color: var(--text-inverse);
        font-size: 0.62rem; font-weight: 800; display: flex; align-items: center; justify-content: center;
      }
    `,
  ],
})
export class NotificationBellComponent {
  private readonly notifications = inject(NotificationService);
  private readonly i18n = inject(I18nService);

  /** Popover alignment against the trigger ('start' in the sidebar, 'end' in the top bar). */
  readonly align = input<'start' | 'center' | 'end'>('end');
  readonly iconClass = input('h-5 w-5');
  /** Open as soon as it renders (the placeholder was clicked before the defer loaded). */
  readonly startOpen = input(false);

  readonly state = signal<'open' | 'closed'>('closed');
  // Same label/badge text as the shell's placeholder (layout/shell.component.ts
  // bellLabel/bellBadge) — kept in step by hand: importing a helper from here
  // into the shell would make this file eager and defeat the @defer.
  readonly label = computed(() => {
    const n = this.notifications.unreadCount();
    return this.i18n.t('Notifications') + (n ? ' (' + n + ')' : '');
  });
  readonly badge = computed(() => {
    const n = this.notifications.unreadCount();
    return n > 9 ? '9+' : n > 0 ? String(n) : '';
  });

  constructor() {
    effect(() => {
      if (this.startOpen()) untracked(() => this.state.set('open'));
    });
  }
}
