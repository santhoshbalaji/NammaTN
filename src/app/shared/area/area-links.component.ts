import { ChangeDetectionStrategy, Component, DestroyRef, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import type { Params } from '@angular/router';
import type { Subscription } from 'rxjs';
import type { AreaNews } from '../../core/areas/area.models';
import { AreaService } from '../../core/areas/area.service';
import { ListCardComponent } from '../../ui/list-card.component';
import { PanelComponent } from '../../ui/panel.component';
import { injectAreaI18n } from './area.i18n';
import { byStorage, dayText, localText, pctText } from './dam-text';
import { districtRef } from './follow-district.component';

interface AreaLink {
  title: string;
  text: string;
  link: string | unknown[];
  params?: Params;
}

/**
 * Where to go next in a district, for the pages most readers land on from a
 * search (police stations and offices): its jobs, ward finder, hospitals,
 * benefits, own page and dams. The links are always there; today's figures
 * are filled in when they arrive, and left out when they do not.
 *
 *   <app-area-links district="Salem" [districtId]="12" />
 */
@Component({
  selector: 'app-area-links',
  imports: [ListCardComponent, PanelComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.tf('More in {name}', { name: name() })" [level]="2">
      <ul>
        @for (l of links(); track l.title) {
          <li><ui-list-card dense chevron [level]="3" [title]="l.title" [description]="l.text" [link]="l.link" [queryParams]="l.params ?? null" /></li>
        }
      </ul>
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(100%, 16rem), 1fr)); }
    li { min-width: 0; }
    ui-list-card { height: 100%; }
  `],
})
export class AreaLinksComponent {
  private readonly areas = inject(AreaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectAreaI18n();

  /** The district's English name. */
  readonly district = input.required<string>();
  readonly districtId = input<number | undefined>();

  private readonly news = signal<AreaNews | null>(null);
  private req?: Subscription;

  private readonly slug = computed(() => districtRef(this.district()).slug);
  readonly name = computed(() => this.i18n.t(this.district()));

  readonly links = computed<AreaLink[]>(() => {
    const { i18n } = this;
    const n = this.news();
    const name = this.name();
    const slug = this.slug();
    const id = this.districtId();
    const holiday = n?.holidays[0];
    const dam = [...(n?.dams ?? [])].sort(byStorage)[0];
    const out: AreaLink[] = [
      {
        title: i18n.t('Government jobs'), link: ['/jobs', slug],
        text: n?.jobTotal ? i18n.tf(n.jobTotal === 1 ? '1 job open now' : '{n} jobs open now', { n: n.jobTotal }) : i18n.t('Jobs here and State exams'),
      },
      { title: i18n.t('Who runs my ward now?'), link: '/my-ward', params: { in: this.district() }, text: i18n.t('Find your town, village and ward') },
      { title: i18n.t('Government hospitals'), link: '/hospitals', params: id ? { district: id } : undefined, text: i18n.t('Hospitals and health centres') },
      { title: i18n.t('Which benefits can I get?'), link: '/benefits', text: i18n.t('See the government schemes meant for you') },
      {
        title: i18n.tf('{name} district', { name }), link: ['/districts', slug],
        text: holiday
          ? i18n.tf('Next holiday: {name}, {day}', { name: i18n.pick(holiday.name, holiday.nameLocal), day: dayText(holiday.date, i18n) })
          : i18n.t('Collector, MLAs, taluks and what is new'),
      },
    ];
    if (dam) {
      out.push({
        title: i18n.t('Dam levels'), link: '/dams', params: { in: slug },
        text: dam.level ? `${localText(dam.name, i18n)}: ${i18n.tf('{pct} full', { pct: pctText(dam.level.pct) })}` : i18n.t('No reading this week'),
      });
    }
    return out;
  });

  constructor() {
    effect(() => {
      const slug = this.slug();
      untracked(() => {
        this.req?.unsubscribe();
        this.news.set(null);
        this.req = this.areas.news(slug).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({ next: (n) => this.news.set(n), error: () => undefined });
      });
    });
  }
}
