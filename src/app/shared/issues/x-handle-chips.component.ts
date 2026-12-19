import { ChangeDetectionStrategy, Component, inject, input } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { XRecipient } from '../../core/social/social.service';

/**
 * Inline links to officials' verified X accounts, shown next to the office or
 * person they belong to (e.g. in an issue's "Relevant public authority" card).
 */
@Component({
  selector: 'app-x-handles',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @for (x of items(); track x.handle) {
      <a class="xh" [href]="'https://x.com/' + x.handle" target="_blank" rel="noopener noreferrer"
        [title]="x.label + ' · ' + i18n.t('X account verified from an official source')"
        [attr.aria-label]="x.label + ' ' + i18n.t('on X') + ': @' + x.handle">
        <span class="x" aria-hidden="true">𝕏</span>{{ '@' + x.handle }}
      </a>
    }
  `,
  styles: [`
    :host { display: contents; }
    .xh {
      display: inline-flex; align-items: center; gap: 0.25rem; max-width: 100%;
      padding: 0.05rem 0.45rem 0.05rem 0.3rem; border: 1px solid var(--border-default); border-radius: 999px;
      background: var(--surface-page); color: var(--text-primary); font-size: 0.74rem; font-weight: 600; line-height: 1.5;
      text-decoration: none; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; vertical-align: middle;
    }
    .xh:hover { border-color: var(--border-strong); background: var(--surface-hover); }
    .xh:focus-visible { outline: 2px solid var(--border-focus); outline-offset: 2px; }
    .x { font-weight: 800; font-size: 0.7rem; }
  `],
})
export class XHandleChipsComponent {
  readonly items = input<XRecipient[]>([]);
  readonly i18n = inject(I18nService);
}
