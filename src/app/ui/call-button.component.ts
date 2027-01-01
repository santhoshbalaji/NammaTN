import { ChangeDetectionStrategy, Component, booleanAttribute, computed, input } from '@angular/core';
import { LucidePhone } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';

/**
 * `ui-call-button` — one large "call this number" button for the top of a page
 * whose visitors mostly come for a phone number (a police station, a power
 * substation). Full width on a phone, 56px tall, so it is easy to hit.
 *
 *   <ui-call-button [label]="i18n.t('Call this station')" [phone]="contact.phone" [loading]="pending()"
 *     [note]="i18n.t('…why this number…')" />
 *
 * `loading` holds the same space while the number is being fetched, so nothing
 * moves when it arrives. An official's number also needs `data-nosnippet` on
 * the element, to stay out of search-result snippets.
 */
@Component({
  selector: 'ui-call-button',
  imports: [HlmButton, LucidePhone],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (loading()) {
      <div class="cb cb--wait" aria-hidden="true"></div>
    } @else if (phone()) {
      <a hlmBtn variant="outline" class="cb" [href]="href()">
        <span class="cb-ico" aria-hidden="true"><svg lucidePhone></svg></span>
        <span class="cb-text"><span class="cb-label">{{ label() }}</span> <span class="cb-num">{{ phone() }}</span></span>
      </a>
      @if (note()) { <p class="cb-note">{{ note() }}</p> }
    }
  `,
  styles: [`
    :host { display: block; min-width: 0; max-width: 26rem; }
    @media (max-width: 767.98px) { :host { max-width: none; } }
    .cb {
      display: flex; align-items: center; justify-content: flex-start; gap: var(--ds-space-sm); width: 100%; min-height: 3.5rem; height: auto;
      padding: var(--ds-space-xs) var(--ds-space-sm); text-align: start; white-space: normal; border-radius: var(--ds-radius-lg);
    }
    .cb--wait { background: var(--surface-muted); }
    .cb-ico { display: grid; place-items: center; flex: 0 0 2.5rem; height: 2.5rem; border-radius: var(--ds-radius-pill); background: var(--brand-fill); color: var(--primary-foreground); }
    .cb-ico svg { width: 1.15rem; height: 1.15rem; }
    .cb-text { display: flex; flex-direction: column; min-width: 0; }
    .cb-label { font-size: var(--ds-text-meta); font-weight: 600; line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .cb-num { font-size: var(--ds-text-section-title); font-weight: 700; line-height: 1.25; color: var(--text-primary); white-space: nowrap; }
    .cb-note { margin: var(--ds-space-2xs) 0 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
  `],
})
export class CallButtonComponent {
  readonly label = input.required<string>();
  /** The number as its source prints it. Empty: nothing is shown. */
  readonly phone = input<string | null | undefined>('');
  /** One line under the button: whose number it is, when that is not obvious. */
  readonly note = input('');
  readonly loading = input(false, { transform: booleanAttribute });

  protected readonly href = computed(() => 'tel:' + (this.phone() ?? '').replace(/[^0-9+]/g, ''));
}
