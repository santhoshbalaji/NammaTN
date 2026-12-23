import { DestroyRef, ChangeDetectionStrategy, Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { LucideMessageCircle } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import type { Subscription } from 'rxjs';
import type { AreaNews, Holiday } from '../../core/areas/area.models';
import { AreaService } from '../../core/areas/area.service';
import { jobName } from '../../pages/jobs/job-text';
import { whatsappUrl } from '../../pages/visit/visit-format';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { displayCase } from '../../ui/display-text';
import { PanelComponent } from '../../ui/panel.component';
import { DamBarComponent } from './dam-bar.component';
import { byStorage, changeText, dayText, daysAway, levelText, localText, pctText } from './dam-text';
import { injectAreaI18n } from './area.i18n';

const DAMS_SHOWN = 3;

/**
 * What is new in one district: its dams, the next government holidays, posts
 * with new officers, government jobs, petitions and citizen reports. Used on the district page
 * and on My Area.
 *
 *   <app-area-today slug="salem" />
 */
@Component({
  selector: 'app-area-today',
  imports: [RouterLink, AsyncComponent, SourceNoteComponent, PanelComponent, DamBarComponent, HlmButton, LucideMessageCircle],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="title()" [level]="2">
      @if (news(); as n) {
        <a actions hlmBtn variant="outline" size="sm" [href]="share()" target="_blank" rel="noopener noreferrer">
          <svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}
        </a>
      }
      <ui-async [state]="state()" skeleton="lines" [skeletonRows]="4" [errorText]="i18n.t('Could not load the news of this district.')" (retry)="load(slug())">
        @if (news(); as n) {
          <div class="grid">
            @if (dams().length) {
              <section aria-labelledby="at-dams">
                <h3 id="at-dams">{{ i18n.t('Dam levels') }}</h3>
                <ul>
                  @for (d of dams(); track d.slug) {
                    <li>
                      <p class="row"><a [routerLink]="['/dams', d.slug]">{{ text(d.name) }}</a>@if (d.level; as l) { <strong>{{ pctText(l.pct) }}</strong> }</p>
                      @if (d.level; as l) { <app-dam-bar [pct]="l.pct" [label]="text(d.name) + ' ' + pctText(l.pct)" /> }
                      <p class="sub">{{ levelText(d, i18n) }}@if (changeText(d, i18n); as c) { · {{ c }} }</p>
                    </li>
                  }
                </ul>
                @if (n.dams.length > dams().length) {
                  <a class="more" routerLink="/dams" [queryParams]="{ in: n.district.slug }">{{ i18n.tf('All {n} dams of this district', { n: n.dams.length }) }}</a>
                } @else { <a class="more" routerLink="/dams">{{ i18n.t('All dams of Tamil Nadu') }}</a> }
              </section>
            }
            <section aria-labelledby="at-hol">
              <h3 id="at-hol">{{ i18n.t('Next government holidays') }}</h3>
              <ul>
                @for (h of n.holidays; track h.date) {
                  <li>
                    <p class="row"><span>{{ i18n.pick(h.name, h.nameLocal) }}</span><strong>{{ away(h) }}</strong></p>
                    <p class="sub">{{ dayText(h.date, i18n) }}@if (h.banks) { · {{ i18n.t('Banks only') }} }@if (h.moon) { · {{ i18n.t('Can move by a day') }} }</p>
                  </li>
                } @empty { <li class="sub">{{ i18n.t('The list for the coming year is not out yet.') }}</li> }
              </ul>
              <a class="more" [href]="n.holidayOrder.url" target="_blank" rel="noopener noreferrer">{{ i18n.t('The government order') }}</a>
            </section>
            <section aria-labelledby="at-off">
              <h3 id="at-off">{{ i18n.t('New officers') }}</h3>
              <ul>
                @for (o of n.officers.slice(0, 4); track o.office + o.post + o.name) {
                  <li>
                    <p class="row"><span>{{ nice(o.name) }}</span></p>
                    <p class="sub">@if (o.officeId) { <a [routerLink]="['/police/offices', o.officeId]">{{ post(o.post) }}</a> } @else { {{ post(o.post) }} }</p>
                  </li>
                } @empty { <li class="sub">{{ i18n.tf('We saw no changes on the official pages in the last {n} days.', { n: n.officerDays }) }}</li> }
              </ul>
              @if (n.officerTotal > 4) { <p class="sub">{{ i18n.tf('{n} posts have new officers in the last {days} days.', { n: n.officerTotal, days: n.officerDays }) }}</p> }
            </section>
            <section aria-labelledby="at-jobs">
              <h3 id="at-jobs">{{ i18n.t('Government jobs') }}</h3>
              <ul>
                @for (j of n.jobs; track j.id) {
                  <li>
                    <p class="row"><a class="clip" [href]="j.url" target="_blank" rel="noopener noreferrer">{{ jobName(j, i18n) }}<span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span></a></p>
                    @if (j.lastDate) { <p class="sub">{{ i18n.tf('Last date: {day}', { day: dayText(j.lastDate, i18n) }) }}</p> }
                  </li>
                } @empty { <li class="sub">{{ i18n.t('The district’s offices list no open job now.') }}</li> }
              </ul>
              <a class="more" [routerLink]="['/jobs', n.district.slug]">{{ n.jobTotal > n.jobs.length ? i18n.tf('All {n} jobs of this district', { n: n.jobTotal }) : i18n.t('Jobs here and State exams') }}</a>
            </section>
            <section aria-labelledby="at-pet">
              <h3 id="at-pet">{{ i18n.t('Petitions and reports') }}</h3>
              <ul>
                @for (p of n.petitions; track p.id) {
                  <li>
                    <p class="row"><a class="clip" [routerLink]="['/makkal-arangam', p.id]">{{ p.title }}</a></p>
                    <p class="sub">{{ i18n.tf(p.signatures === 1 ? '1 signature' : '{n} signatures', { n: p.signatures }) }}</p>
                  </li>
                } @empty { <li class="sub">{{ i18n.t('No petition from this district yet.') }} <a routerLink="/makkal-arangam">{{ i18n.t('Start one') }}</a></li> }
                <li>
                  <p class="row"><a routerLink="/issues" [queryParams]="{ districtId: n.district.id, context: n.district.name }">{{ i18n.t('Citizen reports') }}</a><strong>{{ i18n.tf('{n} open', { n: n.reports.open }) }}</strong></p>
                  <p class="sub">{{ i18n.tf('{n} in the last 30 days', { n: n.reports.month }) }}@if (n.reports.fixed) { · {{ i18n.tf('{n} fixed', { n: n.reports.fixed }) }} }</p>
                </li>
              </ul>
            </section>
          </div>
        }
      </ui-async>
      @if (news(); as n) {
        <ui-source-note foot compact [asOf]="n.damDay || n.today" [asOfLabel]="i18n.t(n.damDay && n.dams.length ? 'Dam report of' : 'Checked on')" [sources]="sources()" />
      }
    </ui-panel>
  `,
  styles: [`
    :host { display: block; }
    .grid { display: grid; gap: var(--ds-space-lg) var(--ds-space-xl); grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr)); }
    section { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
    h3 { margin: 0; font-size: var(--ds-text-label); font-weight: 700; line-height: var(--ds-text-label-leading); color: var(--text-secondary); }
    ul { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm); }
    li { display: grid; gap: 0.2rem; min-width: 0; }
    p { margin: 0; }
    .row { display: flex; justify-content: space-between; align-items: baseline; gap: var(--ds-space-sm); font-size: var(--ds-text-body); line-height: 1.4; color: var(--text-primary); }
    .row > :first-child { min-width: 0; overflow-wrap: anywhere; font-weight: 600; }
    .row strong { flex-shrink: 0; font-size: var(--ds-text-meta); font-weight: 700; }
    .clip { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
    .sub { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .more { font-size: var(--ds-text-meta); font-weight: 600; margin-top: auto; }
    a:not([hlmBtn]) { color: var(--text-brand); text-decoration: none; }
    a:not([hlmBtn]):hover { text-decoration: underline; }
  `],
})
export class AreaTodayComponent {
  private readonly areas = inject(AreaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectAreaI18n();
  readonly levelText = levelText;
  readonly changeText = changeText;
  readonly pctText = pctText;
  readonly dayText = dayText;
  readonly jobName = jobName;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);

  readonly slug = input.required<string>();
  readonly news = signal<AreaNews | null>(null);
  readonly state = signal<AsyncState>('loading');
  private req?: Subscription;

  readonly name = computed(() => this.i18n.t(this.news()?.district.name ?? ''));
  readonly title = computed(() => (this.name() ? this.i18n.tf('What is new in {name}', { name: this.name() }) : this.i18n.t('What is new here')));
  readonly dams = computed(() => [...(this.news()?.dams ?? [])].sort(byStorage).slice(0, DAMS_SHOWN));

  readonly share = computed(() => {
    const n = this.news();
    if (!n) return '';
    const lines = [this.title()];
    for (const d of this.dams().filter((x) => x.level).slice(0, 2)) lines.push(`${this.text(d.name)}: ${levelText(d, this.i18n)} (${pctText(d.level!.pct)})`);
    const h = n.holidays[0];
    if (h) lines.push(this.i18n.tf('Next holiday: {name}, {day}', { name: this.i18n.pick(h.name, h.nameLocal), day: dayText(h.date, this.i18n) }));
    return whatsappUrl(lines, `/districts/${n.district.slug}`, this.i18n.lang());
  });

  readonly sources = computed(() => {
    const n = this.news();
    const out = [{ label: this.i18n.t('Holidays: {order}').replace('{order}', n?.holidayOrder.name ?? ''), href: n?.holidayOrder.url ?? '' }];
    if (n?.damSourceUrl && n.dams.length) out.unshift({ label: this.i18n.t('Daily dam report, TN-SMART, Government of Tamil Nadu'), href: n.damSourceUrl });
    return out;
  });

  constructor() {
    effect(() => {
      const slug = this.slug();
      untracked(() => this.load(slug));
    });
  }

  load(slug: string): void {
    this.req?.unsubscribe();
    this.news.set(null);
    this.state.set('loading');
    this.req = this.areas.news(slug).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (n) => { this.news.set(n); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }

  away(h: Holiday): string { return daysAway(this.news()?.today ?? '', h.date, this.i18n); }
  nice(s: string): string { return displayCase(s); }
  /** "DEPUTY SUPERINTENDENT OF POLICE · Omalur SD" in normal case. */
  post(s: string): string { return s.split(' · ').map((p) => displayCase(p)).join(' · '); }
}
