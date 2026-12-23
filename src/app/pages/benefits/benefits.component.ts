import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { LucideCheck, LucideCircleHelp, LucideLock } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmToggleGroupImports } from '@spartan-ng/helm/toggle-group';
import { type Match, asked, matchAll } from '../../core/benefits/benefit-match';
import type { BenefitBook, BenefitQuestion } from '../../core/benefits/benefits.models';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { MetaService } from '../../core/meta/meta.service';
import { benefitsMeta } from '../../core/meta/page-meta';
import { localText } from '../../shared/area/dam-text';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { FilterChipsComponent } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { PanelComponent } from '../../ui/panel.component';
import { BenefitQuestionsComponent } from './benefit-questions.component';
import { injectBenefitsI18n } from './benefits.i18n';

/**
 * `/benefits` — a few questions, then the schemes a person may qualify for,
 * those to check with the reason, and all schemes. The matching runs here: the
 * answers are never sent or put in the address.
 */
@Component({
  selector: 'app-benefits',
  imports: [
    RouterLink, HlmButton, HlmToggleGroupImports, AsyncComponent, SourceNoteComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent,
    FilterChipsComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PagerComponent, PanelComponent, BenefitQuestionsComponent, LucideCheck, LucideCircleHelp, LucideLock,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="i18n.t('Which benefits can I get?')" [subtitle]="i18n.lang() === 'ta' ? '' : 'எனக்கு எந்த அரசு உதவிகள் கிடைக்கும்?'"
        [description]="i18n.t('Answer a few simple questions to see the pensions, scholarships, loans and other help you may get, and how to apply.')" />

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [errorText]="i18n.t('The schemes could not be loaded. Please try again in a few minutes.')" (retry)="load()">
        @if (book(); as b) {
          @if (asking()) {
            <app-benefit-questions class="top" [questions]="b.questions" [first]="first()" (done)="finish()" />
          } @else if (benefits.answered()) {
            <ui-panel class="top" [level]="2" [title]="i18n.t('Your answers')">
              <button actions hlmBtn variant="outline" size="sm" type="button" (click)="restart()">{{ i18n.t('Start again') }}</button>
              <ul class="mine">
                @for (a of given(); track a.key) {
                  <li><button hlmBtn variant="outline" size="sm" type="button" class="h-auto min-h-8 whitespace-normal py-1 text-left" [attr.aria-label]="i18n.tf('Change this answer: {answer}', { answer: a.text })" (click)="ask(a.key)">{{ a.text }}</button></li>
                }
              </ul>
              @if (skipped().length) {
                <p class="skipped">{{ i18n.t('Skipped') }}:</p>
                <ul class="mine">
                  @for (q of skipped(); track q.key) { <li><button hlmBtn variant="link" size="sm" type="button" class="h-auto whitespace-normal p-0 text-left" (click)="ask(q.key)">{{ text(q.label) }}</button></li> }
                </ul>
              }
            </ui-panel>
          } @else {
            <ui-panel class="top" [level]="2" [title]="i18n.t('Find help for one person')" [description]="i18n.t('Answer for the person who needs help. For a child or a parent, answer as if you were them.')">
              <div class="start">
                <button hlmBtn type="button" (click)="ask('')">{{ i18n.t('Start') }}</button>
                <span>{{ i18n.t('It takes about a minute. You can skip any question.') }}</span>
              </div>
            </ui-panel>
          }
          <p class="private"><svg lucideLock aria-hidden="true"></svg><span><strong>{{ i18n.t('Your answers stay on this device') }}.</strong> {{ i18n.t('We never see them, and they are forgotten when you close this tab.') }}</span></p>

          @if (!asking()) {
            @if (benefits.answered()) {
              <div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" class="views" [value]="view()" (valueChange)="list.setFilters({ show: $any($event) === 'may' ? '' : $any($event), kind: '' })"
                [attr.aria-label]="i18n.t('Which schemes to show')">
                <button hlmToggleGroupItem type="button" class="h-auto min-h-9 min-w-0 flex-auto self-stretch whitespace-normal py-1 leading-snug max-sm:flex-1 max-sm:px-1.5" value="may">{{ i18n.t('You may qualify') }} ({{ found().may.length }})</button>
                <button hlmToggleGroupItem type="button" class="h-auto min-h-9 min-w-0 flex-auto self-stretch whitespace-normal py-1 leading-snug max-sm:flex-1 max-sm:px-1.5" value="check">{{ i18n.t('Check these') }} ({{ found().check.length }})</button>
                <button hlmToggleGroupItem type="button" class="h-auto min-h-9 min-w-0 flex-auto self-stretch whitespace-normal py-1 leading-snug max-sm:flex-1 max-sm:px-1.5" value="all">{{ i18n.t('All schemes') }}</button>
              </div>
              @if (view() === 'may') {
                <p class="lead">{{ i18n.t('Your answers meet the rules we asked about. Read what else is needed; the office decides.') }}</p>
              } @else if (view() === 'check') {
                <p class="lead">{{ i18n.t('You skipped a question, or the official page leaves something open. Look at the reason on each.') }}</p>
              }
            } @else {
              <h2 class="dp-section-title all">{{ i18n.t('All schemes') }}</h2>
            }
            <ui-filter-chips class="dp-chips" controlled [options]="kinds()" [value]="list.get('kind') || 'all'" [ariaLabel]="i18n.t('Kind of help')" (picked)="list.setFilters({ kind: $event === 'all' ? '' : $event })" />
            <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
              [placeholder]="i18n.t('Scheme or word: pension, sewing')" [searchLabel]="i18n.t('Search schemes')" />
            @if (page().total) {
              <ui-result-count class="dp-count" [start]="page().start" [end]="page().end" [total]="page().total" [noun]="i18n.t('schemes')" />
            } @else {
              <p class="none" role="status">{{ i18n.t('No scheme matches here. Try another word, another kind or all schemes.') }}</p>
            }
            <ul class="dp-grid" data-grid="people">
              @for (m of page().items; track m.scheme.slug) {
                <li><ui-list-card dense fullDescription chevron [title]="text(m.scheme.name)" [description]="text(m.scheme.get)" [link]="['/benefits', m.scheme.slug]">
                  @if (view() !== 'all') {
                    <ul class="why">
                      @for (n of m.open; track n) { <li data-fit="unsure"><svg lucideCircleHelp aria-hidden="true"></svg><span><span class="sr-only">{{ i18n.t('To check') }}: </span>{{ text(n.text) }}</span></li> }
                      @if (m.scheme.unclear; as u) { <li data-fit="unsure"><svg lucideCircleHelp aria-hidden="true"></svg><span><span class="sr-only">{{ i18n.t('To check') }}: </span>{{ text(u) }}</span></li> }
                      @for (n of m.met; track n) { <li data-fit="yes"><svg lucideCheck aria-hidden="true"></svg><span><span class="sr-only">{{ i18n.t('Fits') }}: </span>{{ text(n.text) }}</span></li> }
                    </ul>
                    @if (m.scheme.also?.length) { <p class="also"><strong>{{ i18n.t('Also needed') }}:</strong> {{ text(m.scheme.also![0]) }}@if (m.scheme.also!.length > 1) { (+{{ m.scheme.also!.length - 1 }}) }</p> }
                  }
                </ui-list-card></li>
              }
            </ul>
            <ui-pager class="dp-pager" [page]="page().page" [hasMore]="page().page < page().pageCount" [lastPage]="page().pageCount" [pageSize]="list.pageSize()" [pageSizes]="sizes"
              (first)="list.go(1)" (prev)="list.go(page().page - 1)" (next)="list.go(page().page + 1)" (last)="list.go(page().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
          }

          <ui-notice class="dp-notice" tone="warn" [title]="i18n.t('Never pay anyone to get a benefit')">
            {{ i18n.t('Apply only at the office or website named here. If someone asks for a bribe, complain to the Directorate of Vigilance and Anti-Corruption: 1064.') }}
          </ui-notice>
          <ui-source-note class="note" [asOf]="b.checked" [asOfLabel]="i18n.t('Rules checked')"
            [coverage]="i18n.tf('We list {n} schemes, with rules from the departments’ own pages. NammaTN is not a government office and takes no applications. The office that gives the help decides.', { n: b.schemes.length })">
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
    .mine { list-style: none; margin: 0; padding: 0; display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .skipped { margin: var(--ds-space-sm) 0 var(--ds-space-2xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .views { margin-top: var(--ds-space-lg); max-width: 100%; }
    @media (max-width: 560px) { .views { display: flex; width: 100%; } }
    .all { margin-top: var(--ds-space-lg); }
    .lead { margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-label); color: var(--text-secondary); }
    .none { margin: var(--ds-space-lg) 0; color: var(--text-secondary); }
    .why { list-style: none; margin: var(--ds-space-xs) 0 0; padding: 0; display: grid; gap: 0.2rem; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .why li { display: flex; align-items: flex-start; gap: 0.35rem; }
    .why svg { flex: none; width: 0.95rem; height: 0.95rem; margin-top: 0.15rem; color: var(--status-resolved-fg); }
    .why [data-fit='unsure'] svg { color: var(--status-pending-fg); }
    .also { margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .note { margin-top: var(--ds-space-lg); }
    .tell { margin: var(--ds-space-xs) 0 0; }
    .tell a { color: var(--text-brand); font-weight: 600; }
  `],
})
export class BenefitsComponent implements OnInit {
  readonly benefits = inject(BenefitsService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectBenefitsI18n();
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly sizes = [12, 24, 48] as const;

  readonly state = signal<AsyncState>('loading');
  readonly book = signal<BenefitBook | null>(null);
  readonly asking = signal(false);
  readonly first = signal('');
  readonly list = urlListState({ q: '', kind: '', show: '' }, { pageSize: 12, pageSizes: this.sizes, keepScroll: true });

  readonly found = computed(() => matchAll(this.book()?.schemes ?? [], this.benefits.answers(), this.book()?.questions ?? []));
  readonly view = computed(() => {
    const v = this.list.get('show');
    if (!this.benefits.answered() || v === 'all') return 'all';
    return v === 'check' ? 'check' : 'may';
  });
  private readonly searched = computed<Match[]>(() => {
    const v = this.view();
    const rows = v === 'all' ? (this.book()?.schemes ?? []).map((scheme): Match => ({ scheme, verdict: 'check', met: [], open: [] })) : this.found()[v];
    const words = this.list.get('q').trim().toLowerCase().split(/\s+/).filter(Boolean);
    return rows.filter(({ scheme: s }) => {
      const hay = [s.name, s.get, ...(s.more ?? []), ...s.needs.map((n) => n.text)].map((t) => `${t.en} ${t.ta}`).join(' ').toLowerCase();
      return words.every((w) => hay.includes(w));
    });
  });
  readonly kinds = computed(() => {
    const rows = this.searched();
    return [
      { value: 'all', label: this.i18n.t('All kinds of help'), count: rows.length },
      ...(this.book()?.kinds ?? []).map((k) => ({ value: k.key, label: this.text(k.name), count: rows.filter((m) => m.scheme.kind === k.key).length }))
        .filter((k) => k.count || k.value === this.list.get('kind')),
    ];
  });
  readonly page = computed(() => {
    const kind = this.list.get('kind');
    return pageSlice(this.searched().filter((m) => !kind || m.scheme.kind === kind), this.list.page(), this.list.pageSize());
  });

  private readonly askable = computed(() => (this.book()?.questions ?? []).filter((q) => asked(q, this.benefits.answers())));
  readonly given = computed(() => this.askable().flatMap((q) => {
    const vals = this.benefits.answers()[q.key];
    return vals?.length ? [{ key: q.key, text: this.answerText(q, vals) }] : [];
  }));
  readonly skipped = computed(() => this.askable().filter((q) => !this.benefits.answers()[q.key]?.length));

  ngOnInit(): void {
    this.meta.set(benefitsMeta(null, this.i18n));
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.benefits.book().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (b) => { this.book.set(b); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }

  ask(key: string): void {
    this.first.set(key);
    this.asking.set(true);
  }

  finish(): void {
    this.asking.set(false);
    this.list.setFilters({ show: '', kind: '', q: '' });
  }

  restart(): void {
    this.benefits.set({});
    this.ask('');
  }

  private answerText(q: BenefitQuestion, vals: readonly string[]): string {
    if (q.type === 'number') return this.i18n.tf('Age {n}', { n: vals[0] });
    const names = vals.map((v) => q.options?.find((o) => o.value === v)?.label).filter((t) => !!t).map((t) => this.text(t!)).join('; ');
    // "No" and "None of these" say nothing without their question.
    return vals[0] === 'none' || q.key === 'disability' || q.key === 'income' || q.key === 'school' ? `${this.text(q.label)} ${names}` : names;
  }
}
