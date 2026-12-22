import { ChangeDetectionStrategy, Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmButton } from '@spartan-ng/helm/button';
import type { GovTour, TourFares } from '../../core/heritage/heritage.models';
import { HeritageService } from '../../core/heritage/heritage.service';
import { PanelComponent } from '../../ui/panel.component';
import { GovTourCardComponent } from './gov-tour-card.component';
import { injectVisitI18n } from './visit.i18n';

/** Shown before "See government tours". */
const SHOWN = 3;

/** Government tours for one trip or place, as a panel; nothing at all when there are none. */
@Component({
  selector: 'app-gov-tours',
  imports: [RouterLink, HlmButton, PanelComponent, GovTourCardComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (open().length) {
      <ui-panel [title]="heading()" [level]="2" [count]="open().length" [description]="i18n.t('Sold by government companies. You book on their own site.')">
        <a actions hlmBtn variant="link" size="sm" routerLink="/visit/tours">{{ i18n.t('All government tours') }}</a>
        <ul class="dt-list">
          @for (t of open().slice(0, all() ? undefined : FIRST); track t.id) {
            <li><app-gov-tour-card [dense]="true" [tour]="t" [fare]="fares() ? (fares()!.fares[t.id] ?? null) : undefined" /></li>
          }
        </ul>
        @if (!all() && open().length > FIRST) {
          <div><button hlmBtn variant="outline" size="sm" type="button" (click)="all.set(true)">{{ i18n.t('Show all') }}</button></div>
        }
      </ui-panel>
    }
  `,
  styles: [`:host { display: block; min-width: 0; }`],
})
export class GovToursComponent {
  private readonly service = inject(HeritageService);
  protected readonly i18n = injectVisitI18n();
  readonly heading = input.required<string>();
  readonly tours = input<readonly GovTour[]>([]);
  protected readonly FIRST = SHOWN;
  protected readonly all = signal(false);
  protected readonly fares = signal<TourFares | null>(null);
  /** Without the tours an operator has stopped selling. */
  protected readonly open = computed(() => this.tours().filter((t) => !this.fares()?.gone.includes(t.id)));

  constructor() {
    effect(() => {
      if (!this.tours().length) return;
      untracked(() => {
        this.all.set(false);
        if (!this.fares()) this.service.tourFares().subscribe({ next: (f) => this.fares.set(f), error: () => this.fares.set({ fares: {}, gone: [], checkedAt: {} }) });
      });
    });
  }
}
