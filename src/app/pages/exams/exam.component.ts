import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, effect, inject, signal, untracked } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucideMessageCircle } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { map } from 'rxjs';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { matchExam } from '../../core/exams/exam-match';
import type { ExamBook } from '../../core/exams/exams.models';
import { ExamsService } from '../../core/exams/exams.service';
import type { JobRow } from '../../core/jobs/jobs.models';
import { MetaService } from '../../core/meta/meta.service';
import { examsMeta } from '../../core/meta/page-meta';
import { dayText, localText } from '../../shared/area/dam-text';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PageComponent } from '../../ui/page.component';
import { PanelComponent } from '../../ui/panel.component';
import { type Rule, RuleListComponent } from '../benefits/rule-list.component';
import { aheadText, lastDateText } from '../jobs/job-text';
import { whatsappUrl } from '../visit/visit-format';
import { nextDate } from './exam-text';
import { injectExamsI18n } from './exams.i18n';

/** `/exams/:slug` — one recruitment exam: who may write it, the next dates, the stages, where to apply and the official notice. */
@Component({
  selector: 'app-exam',
  imports: [
    RouterLink, HlmButton, AsyncComponent, SourceNoteComponent, EmptyStateComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PageComponent, PanelComponent,
    RuleListComponent, LucideArrowUpRight, LucideMessageCircle,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-page width="narrow">
      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4" [errorText]="i18n.t('The exams could not be loaded. Please try again in a few minutes.')" (retry)="load()">
        @if (exam(); as e) {
          <ui-page-header [eyebrow]="kind()" [title]="text(e.name)" [description]="text(e.posts)">
            <div actions class="row">
              <a hlmBtn class="h-auto min-h-9 max-w-full shrink whitespace-normal py-1.5 text-left" [href]="e.apply.url" target="_blank" rel="noopener">{{ text(e.apply.label) }}<svg lucideArrowUpRight class="h-4 w-4" aria-hidden="true"></svg><span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span></a>
              <a hlmBtn variant="outline" [href]="share()" target="_blank" rel="noopener"><svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}</a>
            </div>
          </ui-page-header>

          <div class="stack">
            <ui-notice tone="muted">{{ e.noticeDay ? i18n.tf('These rules are from the notice of {day}. Read the newest notice before you apply.', { day: dayText(e.noticeDay, i18n, true) }) : i18n.t('These rules are from the board’s own page. Read the newest notice before you apply.') }}</ui-notice>

            <ui-panel [level]="2" [title]="i18n.t('Next dates')">
              @if (e.open.length || e.ahead.length) {
                <ul class="list">
                  @for (j of e.open; track j.id) { <li><a [href]="link(j)" target="_blank" rel="noopener">{{ i18n.tf('Last date: {day}', { day: last(j) }) }}<span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span></a></li> }
                  @for (j of e.ahead; track j.id) { <li>{{ ahead(j) }}@if (!j.planned) { · {{ i18n.t('The last date to apply has passed') }} }@if (j.planned && j.exam) { · {{ i18n.tf('Exam planned for {day}', { day: dayText(j.exam, i18n, true) }) }} }</li> }
                </ul>
              } @else { <p class="plain">{{ i18n.t('No date is announced now. Look on the official website.') }}</p> }
            </ui-panel>

            <ui-panel [level]="2" [title]="i18n.t('Age limit')">
              @if (answered()) { <app-rule-list [rules]="rules().slice(0, 1)" /> } @else { <p class="plain">{{ text(e.age.text) }}</p> }
              <p class="small">{{ i18n.t('Ages count on 1 July of the year of the notice.') }}</p>
            </ui-panel>

            <ui-panel [level]="2" [title]="i18n.t('What you need')">
              @if (answered()) { <p class="verdict" role="status">{{ verdict() }}</p> }
              <app-rule-list [rules]="rules().slice(1)" />
              @if (!answered()) { <div class="row"><a hlmBtn variant="outline" size="sm" routerLink="/exams">{{ i18n.t('Can I write this?') }} {{ i18n.t('Answer the questions') }}</a></div> }
            </ui-panel>

            <ui-panel [level]="2" [title]="i18n.t('Stages of the exam')">
              <ol class="list steps">@for (x of e.stages; track $index) { <li>{{ text(x) }}</li> }</ol>
            </ui-panel>

            <ui-notice tone="warn" [title]="i18n.t('Government jobs are never sold')">
              {{ i18n.t('Do not pay anyone for a post. Apply only to the office named in the official notice. If someone asks for money, call the cybercrime helpline 1930.') }}
            </ui-notice>
            <ui-source-note [asOf]="book()!.checked" [asOfLabel]="i18n.t('Rules checked')" [sources]="[{ label: text(e.notice.label), href: e.notice.url }]">
              <p class="small">{{ i18n.t('Is something missing or wrong?') }} <a routerLink="/feedback">{{ i18n.t('Tell us') }}</a></p>
            </ui-source-note>

            <ui-panel plain [level]="2" [title]="others().length ? i18n.t('Other exams of this kind') : ''">
              <ul class="others">
                @for (o of others(); track o.slug) { <li><ui-list-card dense chevron [title]="text(o.name)" [description]="text(o.posts)" [link]="['/exams', o.slug]" /></li> }
              </ul>
              <div class="row"><a hlmBtn variant="outline" size="sm" routerLink="/exams">{{ i18n.t('See all exams') }}</a></div>
            </ui-panel>
          </div>
        } @else {
          <ui-empty-state [message]="i18n.t('We have no exam at this address.')"><a actions hlmBtn variant="outline" routerLink="/exams">{{ i18n.t('See all exams') }}</a></ui-empty-state>
        }
      </ui-async>
    </ui-page>
  `,
  styles: [`
    :host { display: block; }
    .row { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .stack { display: grid; gap: var(--ds-space-md); margin-top: var(--ds-space-md); }
    .list { margin: 0; padding-left: 1.2rem; display: grid; gap: var(--ds-space-xs); list-style: disc; overflow-wrap: anywhere; }
    .list a, .small a { color: var(--text-brand); font-weight: 600; }
    .steps { list-style: decimal; }
    .plain { margin: 0; }
    .verdict { margin: 0; font-weight: 600; }
    .small { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .others { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm); grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); }
    .others li { display: flex; min-width: 0; }
    .others li > * { flex: 1; min-width: 0; }
  `],
})
export class ExamComponent implements OnInit {
  private readonly exams = inject(ExamsService);
  private readonly answers = inject(BenefitsService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectExamsI18n();
  readonly dayText = dayText;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly last = (j: JobRow) => lastDateText(j, this.i18n);
  readonly ahead = (j: JobRow) => aheadText(this.book()!.today, j, this.i18n);
  readonly link = (j: JobRow) => (this.i18n.lang() === 'ta' && j.urlLocal) || j.url;

  readonly state = signal<AsyncState>('loading');
  readonly book = signal<ExamBook | null>(null);
  private readonly slug = toSignal(inject(ActivatedRoute).paramMap.pipe(map((p) => p.get('slug') ?? '')), { initialValue: '' });
  readonly exam = computed(() => this.book()?.exams.find((e) => e.slug === this.slug()) ?? null);
  readonly kind = computed(() => { const k = this.book()?.kinds.find((x) => x.key === this.exam()?.kind); return k ? this.text(k.name) : ''; });
  readonly others = computed(() => { const e = this.exam(); return e ? this.book()!.exams.filter((x) => x.kind === e.kind && x !== e) : []; });

  readonly answered = computed(() => this.answers.answered(this.book()?.questions ?? []));
  private readonly match = computed(() => { const e = this.exam(); return e ? matchExam(e, this.answers.answers(), this.book()!.questions) : null; });
  /** The age rule first, then what is needed, then the rules nobody was asked about. */
  readonly rules = computed<Rule[]>(() => {
    const e = this.exam();
    if (!e) return [];
    const own = this.match()!.rules.map((r) => ({ text: r.text, fit: this.answered() ? r.fit : null }));
    return [...own, ...(e.also ?? []).map((text) => ({ text, fit: null })), ...(e.unclear ? [{ text: e.unclear, fit: 'unsure' as const }] : [])];
  });
  readonly verdict = computed(() => {
    const v = this.match()?.verdict;
    return this.i18n.t(v === 'may' ? 'By your answers, you may write this exam.' : v === 'check' ? 'By your answers, some rules need checking.' : 'By your answers, this exam does not fit you.');
  });
  readonly share = computed(() => {
    const e = this.exam();
    return e ? whatsappUrl([this.text(e.name), this.text(e.age.text), nextDate(e, this.i18n)], `/exams/${e.slug}`, this.i18n.lang()) : '';
  });

  constructor() {
    effect(() => {
      const e = this.exam();
      if (!this.book()) return;
      const m = e ? examsMeta({ slug: e.slug, name: this.text(e.name), posts: this.text(e.posts) }, this.i18n) : null;
      untracked(() => (m ? this.meta.set(m) : this.meta.noindex()));
    });
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.exams.book().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (b) => { this.book.set(b); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }
}
