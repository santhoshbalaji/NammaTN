import { ChangeDetectionStrategy, Component, DestroyRef, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import type { Subscription } from 'rxjs';
import { HlmButton } from '@spartan-ng/helm/button';
import type { AreaNews } from '../../core/areas/area.models';
import { AreaService } from '../../core/areas/area.service';
import { TN_POLICE_PORTAL } from '../../core/police/police-services';
import { ListCardComponent } from '../../ui/list-card.component';
import { PanelComponent } from '../../ui/panel.component';
import { injectAreaI18n } from './area.i18n';
import { FollowDistrictComponent, districtRef } from './follow-district.component';

/**
 * What a reader can do next on a police page, right after its officers: most
 * arrive from a search for a name or number and leave again. Two panels:
 * "What next?" (report a civic problem, follow the district, or go to the
 * official police services) and "Jobs and benefits for you".
 *
 *   <app-next-steps district="Salem" [districtId]="12" place="Podanur" servicesAnchor="police-services" />
 */
@Component({
  selector: 'app-next-steps',
  imports: [RouterLink, HlmButton, FollowDistrictComponent, ListCardComponent, PanelComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.t('What next?')" [level]="2">
      <div class="ns-step">
        <div>
          <h3>{{ i18n.tf('Broken road, street light or water near {name}?', { name: place() || name() }) }}</h3>
          <p>{{ i18n.t('Report it on NammaTN. Everyone can see it, with the office responsible named.') }}</p>
        </div>
        <a hlmBtn size="sm" class="ns-btn" routerLink="/report" [queryParams]="districtId() ? { districtId: districtId() } : null">{{ i18n.t('Report a problem') }}</a>
      </div>
      <div class="ns-step">
        <div>
          <h3>{{ i18n.tf('Know what is new in {name}', { name: name() }) }}</h3>
          <p>{{ i18n.t('Holidays, government jobs and new officers. At most one message a day. No account needed.') }}</p>
        </div>
        <app-follow-district class="ns-btn" [district]="ref()" />
      </div>
      <p class="ns-police">
        {{ i18n.t('A crime, FIR or lost document?') }}
        @if (servicesAnchor(); as a) { <a [routerLink]="[]" [fragment]="a" queryParamsHandling="preserve">{{ i18n.t('Use the official police services') }}</a> }
        @else { <a [href]="portal" target="_blank" rel="noopener noreferrer">{{ i18n.t('Use the official police services') }}</a> }
      </p>
    </ui-panel>

    <ui-panel [title]="i18n.t('Jobs and benefits for you')" [level]="2">
      <ul>
        <li><ui-list-card dense chevron [level]="3" [title]="i18n.tf('Government jobs in {name}', { name: name() })" [description]="jobs()" [link]="['/jobs', ref().slug]" /></li>
        <li><ui-list-card dense chevron [level]="3" [title]="i18n.t('Which government jobs suit me?')" [description]="i18n.t('Answer a few questions to see your exams')" link="/exams" /></li>
        <li><ui-list-card dense chevron [level]="3" [title]="i18n.t('Which benefits can I get?')" [description]="i18n.t('Answer a few questions to see your schemes')" link="/benefits" /></li>
      </ul>
    </ui-panel>
  `,
  styles: [`
    :host { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .ns-step { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-sm) var(--ds-space-md); }
    .ns-step > div { min-width: 0; }
    .ns-step + .ns-step, .ns-police { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); }
    .ns-step h3 { margin: 0; font-size: var(--ds-text-body); font-weight: 650; line-height: var(--ds-text-body-leading); color: var(--text-primary); }
    .ns-step p, .ns-police { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .ns-btn { flex-shrink: 0; height: auto; min-height: 2.25rem; }
    .ns-police a { font-weight: 600; color: var(--text-brand); }
    ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); }
    li { min-width: 0; }
    /* Phones: the button goes under its text, full width and 44px tall. */
    @media (max-width: 767.98px) {
      .ns-step { flex-direction: column; align-items: stretch; }
      .ns-btn { min-height: 2.75rem; }
      .ns-btn ::ng-deep button { width: 100%; }
    }
  `],
})
export class NextStepsComponent {
  private readonly areas = inject(AreaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectAreaI18n();
  protected readonly portal = TN_POLICE_PORTAL;

  /** The district's English name. */
  readonly district = input.required<string>();
  readonly districtId = input<number | undefined>();
  /** What the reader calls this place (a station's name); the district when empty. */
  readonly place = input('');
  /** The id of the page's own list of official police services; without one the link opens the police portal. */
  readonly servicesAnchor = input('');

  private readonly news = signal<AreaNews | null>(null);
  private req?: Subscription;
  protected readonly ref = computed(() => districtRef(this.district()));
  readonly name = computed(() => this.i18n.t(this.district()));
  protected readonly jobs = computed(() => {
    const n = this.news()?.jobTotal;
    return n ? this.i18n.tf(n === 1 ? '1 job open now' : '{n} jobs open now', { n }) : this.i18n.t('Jobs here and State exams');
  });

  constructor() {
    effect(() => {
      const { slug } = this.ref();
      untracked(() => {
        this.req?.unsubscribe();
        this.news.set(null);
        this.req = this.areas.sharedNews(slug).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({ next: (n) => this.news.set(n), error: () => undefined });
      });
    });
  }
}
