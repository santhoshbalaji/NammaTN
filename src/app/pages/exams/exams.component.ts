import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { LucideCalendarClock, LucideLock } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { type ExamMatch, matchExam } from '../../core/exams/exam-match';
import type { Exam, ExamBook } from '../../core/exams/exams.models';
import { ExamsService } from '../../core/exams/exams.service';
import { MetaService } from '../../core/meta/meta.service';
import { examsMeta } from '../../core/meta/page-meta';
import { VisitStatsService } from '../../core/visitors/visit-stats.service';
import { localText } from '../../shared/area/dam-text';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DirectoryPageComponent } from '../../ui/directory-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { AnswerSummaryComponent } from '../benefits/answer-summary.component';
import { BenefitQuestionsComponent } from '../benefits/benefit-questions.component';
import { RuleListComponent } from '../benefits/rule-list.component';
import { nextDate } from './exam-text';
import { injectExamsI18n } from './exams.i18n';

interface Group {
  key: string;
  title: string;
  note: string;
  empty?: string;
  exams: ExamMatch[];
}

/**
 * `/exams` — which government jobs suit me: a few questions, then the big
 * recruitment exams a person may write, those to check and those that do not
 * fit, each with the reason. The answers stay in the browser.
 */
@Component({
  selector: 'app-exams',
  imports: [
    RouterLink, HlmButton, AsyncComponent, SourceNoteComponent, DirectoryPageComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PanelComponent,
    AnswerSummaryComponent, BenefitQuestionsComponent, RuleListComponent, LucideCalendarClock, LucideLock,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Which government jobs suit me?')" [subtitle]="i18n.lang() === 'ta' ? '' : 'எனக்கு ஏற்ற அரசு வேலைகள் எவை?'"
        [description]="i18n.t('Answer a few simple questions to see the government exams you may write, with the age limit, the stages and the next dates.')">
        <a actions hlmBtn variant="outline" size="sm" routerLink="/jobs">{{ i18n.t('Jobs open now') }}</a>
      </ui-page-header>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [errorText]="i18n.t('The exams could not be loaded. Please try again in a few minutes.')" (retry)="load()">
        @if (book(); as b) {
          @if (asking()) {
            <app-benefit-questions class="top" [questions]="b.questions" [first]="first()" (done)="finish()" />
          } @else if (answered()) {
            <app-answer-summary class="top" [questions]="b.questions" (change)="ask($event)" (restart)="restart()" />
          } @else {
            <ui-panel class="top" [level]="2" [title]="i18n.t('Find the exams for you')">
              <div class="start">
                <button hlmBtn type="button" (click)="ask('')">{{ i18n.t('Start') }}</button>
                <span>{{ i18n.t('It takes about a minute. You can skip any question.') }}</span>
              </div>
            </ui-panel>
          }
          <p class="private"><svg lucideLock aria-hidden="true"></svg><span><strong>{{ i18n.t('Your answers stay on this device') }}.</strong> {{ i18n.t('We never see them, and they are forgotten when you close this tab.') }}</span></p>

          @if (!asking()) {
            @for (g of groups(); track g.key) {
              <section class="dp-section" [attr.aria-labelledby]="'ex-' + g.key">
                <h2 class="dp-section-title" [id]="'ex-' + g.key">{{ g.title }}@if (answered()) { ({{ g.exams.length }}) }</h2>
                @if (g.exams.length ? g.note : g.empty; as note) { <p class="dp-section-note">{{ note }}</p> }
                <ul class="dp-grid" data-grid="people">
                  @for (m of g.exams; track m.exam.slug) {
                    <li><ui-list-card dense fullDescription chevron [title]="text(m.exam.name)" [description]="text(m.exam.posts)" [link]="['/exams', m.exam.slug]">
                      @if (answered()) { <app-rule-list compact [rules]="shown(m, g.key)" /> }
                      @if (next(m.exam); as d) { <p class="when"><svg lucideCalendarClock aria-hidden="true"></svg>{{ d }}</p> }
                    </ui-list-card></li>
                  }
                </ul>
              </section>
            }
            <ui-panel class="top" [level]="2" [title]="i18n.t('Hear about new jobs')" [description]="i18n.t('Follow your district to get an alert in the evening when its offices announce a new job.')">
              <div class="start"><a hlmBtn variant="outline" routerLink="/my-area">{{ i18n.t('Choose my district') }}</a></div>
            </ui-panel>
          }

          <ui-notice class="dp-notice" tone="warn" [title]="i18n.t('Government jobs are never sold')">
            {{ i18n.t('Do not pay anyone for a post. Apply only to the office named in the official notice. If someone asks for money, call the cybercrime helpline 1930.') }}
          </ui-notice>
          <ui-source-note class="note" [asOf]="b.checked" [asOfLabel]="i18n.t('Rules checked')"
            [coverage]="i18n.tf('We list {n} big exams of the State, with the rules of the last official notice of each. NammaTN is not a government office and takes no applications.', { n: b.exams.length })">
            <p class="tell">{{ i18n.t('Is something missing or wrong?') }} <a routerLink="/feedback">{{ i18n.t('Tell us') }}</a></p>
          </ui-source-note>
        }
      </ui-async>
    </ui-directory-page>
  `,
  styles: [`
    :host { display: block; }
    .top { display: block; margin-top: var(--ds-space-md); }
    .start { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-sm); color: var(--text-secondary); }
    .private { display: flex; align-items: flex-start; gap: var(--ds-space-xs); margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .private svg { flex: none; width: 1rem; height: 1rem; margin-top: 0.15rem; }
    .when { display: flex; align-items: flex-start; gap: 0.35rem; margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); font-weight: 600; }
    .when svg { flex: none; width: 0.95rem; height: 0.95rem; margin-top: 0.15rem; }
    .note { margin-top: var(--ds-space-lg); }
    .tell { margin: var(--ds-space-xs) 0 0; }
    .tell a { color: var(--text-brand); font-weight: 600; }
  `],
})
export class ExamsComponent implements OnInit {
  private readonly exams = inject(ExamsService);
  private readonly answers = inject(BenefitsService);
  private readonly stats = inject(VisitStatsService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectExamsI18n();
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly next = (e: Exam) => nextDate(e, this.i18n);

  readonly state = signal<AsyncState>('loading');
  readonly book = signal<ExamBook | null>(null);
  readonly asking = signal(false);
  readonly first = signal('');

  readonly answered = computed(() => this.answers.answered(this.book()?.questions ?? []));
  private readonly found = computed(() => (this.book()?.exams ?? []).map((e) => matchExam(e, this.answers.answers(), this.book()!.questions)));
  /** By verdict once there are answers, else by kind of work. */
  readonly groups = computed<Group[]>(() => {
    const t = (k: string) => this.i18n.t(k);
    const all = this.found();
    if (!this.answered()) return (this.book()?.kinds ?? []).map((k) => ({ key: k.key, title: this.text(k.name), note: '', exams: all.filter((m) => m.exam.kind === k.key) }));
    const of = (v: ExamMatch['verdict']) => all.filter((m) => m.verdict === v);
    return [
      { key: 'may', title: t('You may write these'), note: t('Your answers meet the rules we asked about. Read the other rules on each page.'), empty: t('None of the exams listed here fits all your answers.'), exams: of('may') },
      { key: 'check', title: t('Check these'), note: t('You skipped a question, your age is near a limit or fits only some posts, or the last notice is old.'), exams: of('check') },
      { key: 'no', title: t('Not for you, by your answers'), note: t('The reason is on each. Age limits are higher for persons with a disability, ex-servicemen and destitute widows.'), exams: of('no') },
    ].filter((g) => g.exams.length || g.key === 'may');
  });

  /** A card that does not fit shows only why. */
  shown(m: ExamMatch, group: string): ExamMatch['rules'] {
    if (group === 'no') return m.rules.filter((r) => r.fit === 'no');
    return m.exam.unclear ? [...m.rules, { text: m.exam.unclear, fit: 'unsure' }] : m.rules;
  }

  ngOnInit(): void {
    this.meta.set(examsMeta(null, this.i18n));
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.exams.book().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (b) => { this.book.set(b); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }

  ask(key: string): void {
    this.first.set(key);
    this.asking.set(true);
  }

  finish(): void {
    this.stats.action('Finish the exam finder');
    this.asking.set(false);
  }

  restart(): void {
    this.answers.clear(this.book()?.questions ?? []);
    this.ask('');
  }
}
