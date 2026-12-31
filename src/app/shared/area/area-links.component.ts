import { ChangeDetectionStrategy, Component, DestroyRef, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import type { Subscription } from 'rxjs';
import { HlmButton } from '@spartan-ng/helm/button';
import { AreaService } from '../../core/areas/area.service';
import { PanelComponent } from '../../ui/panel.component';
import { injectAreaI18n } from './area.i18n';
import { districtRef } from './follow-district.component';

/**
 * A district's other pages as small chips, for the pages most readers land on
 * from a search (police stations and offices). `app-next-steps` holds the
 * main ones. The dams chip shows only where the district has dams.
 *
 *   <app-area-links district="Salem" [districtId]="12" />
 */
@Component({
  selector: 'app-area-links',
  imports: [RouterLink, HlmButton, PanelComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.tf('More in {name}', { name: name() })" [level]="2">
      <ul>
        <li><a hlmBtn variant="outline" size="sm" class="chip" routerLink="/my-ward" [queryParams]="{ in: district() }">{{ i18n.t('My ward') }}</a></li>
        <li><a hlmBtn variant="outline" size="sm" class="chip" routerLink="/hospitals" [queryParams]="districtId() ? { district: districtId() } : null">{{ i18n.t('Hospitals') }}</a></li>
        <li><a hlmBtn variant="outline" size="sm" class="chip" [routerLink]="['/districts', slug()]">{{ i18n.t('District page') }}</a></li>
        @if (dams()) { <li><a hlmBtn variant="outline" size="sm" class="chip" routerLink="/dams" [queryParams]="{ in: slug() }">{{ i18n.t('Dam levels') }}</a></li> }
      </ul>
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    ul { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .chip { border-radius: var(--ds-radius-pill); height: auto; min-height: 2.25rem; }
    @media (max-width: 767.98px) { .chip { min-height: 2.75rem; } }
  `],
})
export class AreaLinksComponent {
  private readonly areas = inject(AreaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectAreaI18n();

  /** The district's English name. */
  readonly district = input.required<string>();
  readonly districtId = input<number | undefined>();

  protected readonly dams = signal(false);
  private req?: Subscription;

  protected readonly slug = computed(() => districtRef(this.district()).slug);
  readonly name = computed(() => this.i18n.t(this.district()));

  constructor() {
    effect(() => {
      const slug = this.slug();
      untracked(() => {
        this.req?.unsubscribe();
        this.dams.set(false);
        this.req = this.areas.sharedNews(slug).pipe(takeUntilDestroyed(this.destroyRef))
          .subscribe({ next: (n) => this.dams.set(!!n.dams.length), error: () => undefined });
      });
    });
  }
}
