import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { LucideExternalLink } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { AppConfigService } from '../../core/config/app-config.service';
import { NoticeComponent } from '../../ui/notice.component';
import { INDEPENDENCE_LABEL, INDEPENDENCE_NOTICE } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

/**
 * The permanent label on every NammaTN Makkal Arangam page (list, petition,
 * start): "Independent — not the Government's Makkal Arangam portal", on a
 * boxed brand `ui-notice`, with what a petition here is and is not. Once the
 * Government's own portal (G.O.(Ms) No.31) is launched and configured
 * (`/app-config` `officialMakkalArangamUrl`), it links there; until then there
 * is no link.
 *
 *   <app-petition-independence class="dp-notice" />
 */
@Component({
  selector: 'app-petition-independence',
  imports: [NoticeComponent, HlmButton, LucideExternalLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'pi-host' },
  template: `
    <ui-notice tone="brand" boxed [title]="i18n.t(label)">
      {{ i18n.t(notice) }}
      @if (officialUrl(); as href) {
        <a actions hlmBtn variant="outline" size="sm" [href]="href" target="_blank" rel="noopener noreferrer">
          {{ i18n.t('Open the Government’s Makkal Arangam portal') }}<svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg>
          <span class="sr-only">{{ i18n.t('(opens in a new tab)') }}</span>
        </a>
      }
    </ui-notice>
  `,
  styles: [`:host { display: block; }`],
})
export class PetitionIndependenceComponent {
  protected readonly i18n = injectPetitionsI18n();
  private readonly config = inject(AppConfigService);

  protected readonly label = INDEPENDENCE_LABEL;
  protected readonly notice = INDEPENDENCE_NOTICE;

  /** The Government's portal, only when configured as an https:// URL. */
  readonly officialUrl = computed(() => {
    const url = this.config.config()?.officialMakkalArangamUrl?.trim() ?? '';
    return url.startsWith('https://') ? url : '';
  });
}
