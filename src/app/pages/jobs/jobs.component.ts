import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucideCalendarClock, LucideFileText, LucideLandmark, LucideLock, LucideMapPin } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmToggleGroupImports } from '@spartan-ng/helm/toggle-group';
import { map } from 'rxjs';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { type JobMatch, type Place, byFit, matchJob, placeOfJob } from '../../core/jobs/job-match';
import type { JobBoard, JobRow } from '../../core/jobs/jobs.models';
import { JobsService } from '../../core/jobs/jobs.service';
import { MetaService } from '../../core/meta/meta.service';
import { jobsMeta } from '../../core/meta/page-meta';
import { VisitStatsService } from '../../core/visitors/visit-stats.service';
import { dayText, localText } from '../../shared/area/dam-text';
import { FollowDistrictComponent, districtRef } from '../../shared/area/follow-district.component';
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
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { AnswerSummaryComponent } from '../benefits/answer-summary.component';
import { BenefitQuestionsComponent } from '../benefits/benefit-questions.component';
import { JobPostsComponent } from './job-posts.component';
import { aheadText, clockText, daysLeft, jobName, jobSubtitle, lastDateText, leftText, matches, placeText, staleSources } from './job-text';
import { injectJobsI18n } from './jobs.i18n';

/** A district's slug is its name in small letters: "the-nilgiris". */
const englishName = (slug: string) => slug.split('-').map((w) => w.charAt(0).toUpperCase() + w.slice(1)).join(' ');

/**
 * `/jobs` and `/jobs/:district` — the government jobs one can apply for now,
 * and the exams ahead, from the recruiting offices' own pages. On a district's
 * page its own jobs come first, then the exams open to everyone.
 */
@Component({
  selector: 'app-jobs',
  imports: [
    RouterLink, HlmBadge, HlmButton, HlmToggleGroupImports, AsyncComponent, SourceNoteComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent,
    FilterChipsComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PagerComponent, PanelComponent, SelectDirective, StatTileComponent, FollowDistrictComponent,
    AnswerSummaryComponent, BenefitQuestionsComponent, JobPostsComponent, LucideArrowUpRight, LucideCalendarClock, LucideFileText, LucideLandmark, LucideLock, LucideMapPin,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-directory-page>
      <ui-page-header class="dp-head" [title]="title()" [subtitle]="i18n.lang() === 'ta' || slug() ? '' : 'அரசு வேலைவாய்ப்பு'"
        [description]="slug() ? i18n.t('Jobs from the district administration, and the exams open to everyone in Tamil Nadu.') : i18n.t('Last dates and official notices from 38 districts, TNPSC and TRB, checked every day.')">
        <div actions class="acts">
          @if (followed(); as d) { <app-follow-district [district]="d" /> }
          <a hlmBtn variant="outline" size="sm" routerLink="/exams">{{ i18n.t('Big exams') }}</a>
          @if (slug()) { <a hlmBtn variant="outline" size="sm" routerLink="/jobs">{{ i18n.t('See all jobs') }}</a> }
        </div>
      </ui-page-header>

      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="6" [emptyText]="i18n.t('We have no district at this address.')"
        [errorText]="i18n.t('The jobs could not be loaded. Please try again in a few minutes.')" (retry)="load()">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/jobs">{{ i18n.t('See all jobs') }}</a>
        @if (board(); as b) {
          <ui-notice class="dp-notice" tone="warn" [title]="i18n.t('Government jobs are never sold')">
            {{ i18n.t('Do not pay anyone for a post. Apply only to the office named in the official notice. If someone asks for money, call the cybercrime helpline 1930.') }}
          </ui-notice>
          @if (asking()) {
            <app-benefit-questions class="top" [questions]="b.questions" [first]="first()" (done)="finish()" />
          } @else if (answered()) {
            <app-answer-summary class="top" [questions]="b.questions" (change)="ask($event)" (restart)="restart()" />
          } @else {
            <ui-panel class="top" [level]="2" [title]="i18n.t('Find the jobs for you')" [description]="i18n.t('Your age, studies and experience against what each notice asks for.')">
              <div class="start">
                <button hlmBtn type="button" (click)="ask('')">{{ i18n.t('Start') }}</button>
                <span>{{ i18n.t('It takes about a minute. You can skip any question.') }}</span>
              </div>
            </ui-panel>
          }
          <p class="private"><svg lucideLock aria-hidden="true"></svg><span><strong>{{ i18n.t('Your answers stay on this device') }}.</strong> {{ i18n.t('We never see them, and they are forgotten when you close this tab.') }}</span></p>
          @if (!asking()) {
          <div class="dp-kpis" role="group" [attr.aria-label]="i18n.t('Jobs at a glance')">
            <ui-stat-tile wrap [value]="open().length" [label]="i18n.t('You can apply now')" />
            <ui-stat-tile wrap [value]="endingSoon()" [label]="i18n.t('Last date within 7 days')" />
            <ui-stat-tile wrap [value]="fresh()" [label]="i18n.t('New in the last 3 days')" />
            <ui-stat-tile wrap [value]="b.ahead.length" [label]="i18n.t('Exams coming up')" />
          </div>
          <div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" class="views" [value]="view()"
            (valueChange)="list.setFilters({ view: $event === 'ahead' ? 'ahead' : '', kind: '', fit: '' })" [attr.aria-label]="i18n.t('What to show')">
            <button hlmToggleGroupItem type="button" value="open">{{ i18n.t('You can apply now') }}</button>
            <button hlmToggleGroupItem type="button" value="ahead">{{ i18n.t('Coming up') }}</button>
          </div>
          @if (view() === 'open') {
            <ui-filter-chips class="dp-chips" controlled [options]="kinds()" [value]="list.get('kind') || 'all'" [ariaLabel]="i18n.t('Kind of work')"
              (picked)="list.setFilters({ kind: $event === 'all' ? '' : $event })" />
            @if (answered()) {
              <ui-filter-chips class="dp-chips" controlled [options]="fits()" [value]="fitPicked()" [ariaLabel]="i18n.t('How well it fits')"
                (picked)="list.setFilters({ fit: $event === 'may' ? '' : $event })" />
              <p class="lead">{{ i18n.t('By your answers. The office decides; read the notice before you apply.') }} <a routerLink="/exams">{{ i18n.t('See every post you can aim for') }}</a></p>
            }
          }
          <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
            [placeholder]="i18n.t('Job, degree or place: nurse, B.Com.')" [searchLabel]="i18n.t('Search jobs')">
            @if (view() === 'open') {
              <select hlmSelect [attr.aria-label]="i18n.t('District')" (change)="toDistrict($any($event.target).value)">
                <option value="">{{ i18n.t('All districts') }}</option>
                @for (d of districts(); track d.slug) { <option [value]="d.slug" [selected]="d.slug === slug()">{{ d.label }}</option> }
              </select>
              <select hlmSelect [attr.aria-label]="i18n.t('Sort by')" (change)="list.setFilters({ sort: $any($event.target).value })">
                @if (answered()) { <option value="">{{ i18n.t('Best match first') }}</option> }
                <option [value]="answered() ? 'date' : ''" [selected]="list.get('sort') === 'date'">{{ i18n.t('Last date first') }}</option>
                <option value="new" [selected]="list.get('sort') === 'new'">{{ i18n.t('Newest first') }}</option>
              </select>
            }
          </ui-directory-toolbar>
          @if (view() === 'ahead') {
            <ui-notice class="dp-notice" tone="muted">{{ i18n.t('Dates in the yearly planner can change. Check the official notice when it comes.') }}</ui-notice>
          } @else if (slug() && !ownOpen()) {
            <ui-notice class="dp-notice" tone="muted">{{ i18n.t('The district administration lists no open job now. The exams below are open to everyone in Tamil Nadu.') }}</ui-notice>
          }
          @if (page().total) {
            <ui-result-count class="dp-count" [start]="page().start" [end]="page().end" [total]="page().total" [noun]="i18n.t('jobs')" />
          } @else {
            <p class="none" role="status">{{ i18n.t(fitPicked() === 'may' ? 'No open job fits all your answers now. Look under “To check”, or see the posts you can aim for.' : 'No job matches. Try another word or see all kinds.') }}</p>
          }
          <ul class="dp-grid" data-grid="people">
            @for (m of page().items; track m.job.id) {
              @let j = m.job;
              <li><ui-list-card dense fullDescription [title]="heading(m)" [description]="subtitle(j)" [trailing]="view() === 'open' ? left(j) : ''">
                <ng-container badges>
                  @if (answered() && view() === 'open') { <span hlmBadge [variant]="badge[placeOfJob(m)]">{{ i18n.t(said[placeOfJob(m)]) }}</span> }
                  @if (j.new) { <span hlmBadge variant="brand">{{ i18n.t('New') }}</span> }
                  @if (j.contract) { <span hlmBadge variant="outline">{{ i18n.t('Contract or temporary') }}</span> }
                  @if (view() === 'ahead') { <span hlmBadge variant="outline">{{ i18n.t(j.planned ? 'Planned' : 'Applications closed') }}</span> }
                </ng-container>
                <ng-container meta>
                  <span><svg lucideMapPin aria-hidden="true"></svg>{{ place(j) }}</span>
                  @if (!j.district) { <span><svg lucideLandmark aria-hidden="true"></svg>{{ text(j.office) }}</span> }
                </ng-container>
                @if (view() === 'ahead') {
                  <p class="when"><svg lucideCalendarClock aria-hidden="true"></svg>{{ ahead(j) }}</p>
                  @if (j.planned && j.exam) { <p class="also">{{ i18n.tf('Exam planned for {day}', { day: dayText(j.exam, i18n, true) }) }}</p> }
                } @else {
                  <p class="when" [class.soon]="soon(j)"><svg lucideCalendarClock aria-hidden="true"></svg>{{ i18n.tf('Last date: {day}', { day: last(j) }) }}</p>
                  @if (j.exam) { <p class="also">{{ i18n.tf('Exam on {day}', { day: dayText(j.exam, i18n, true) }) }}</p> }
                }
                @if (view() === 'open') { <app-job-posts [match]="m" /> }
                <p class="acts">
                  <a hlmBtn variant="outline" size="sm" [href]="link(j)" target="_blank" rel="noopener" [attr.aria-label]="(j.planned ? i18n.t('Yearly planner') : i18n.t('Official notice')) + ': ' + name(j) + ' (' + i18n.t('opens in a new tab') + ')'">
                    {{ j.planned ? i18n.t('Yearly planner') : i18n.t('Official notice') }}<svg lucideArrowUpRight class="h-4 w-4" aria-hidden="true"></svg>
                  </a>
                  @if (j.formUrl) {
                    <a hlmBtn variant="ghost" size="sm" [href]="j.formUrl" target="_blank" rel="noopener" [attr.aria-label]="i18n.t('Application form') + ': ' + name(j) + ' (' + i18n.t('opens in a new tab') + ')'">
                      <svg lucideFileText class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Application form') }}
                    </a>
                  }
                </p>
              </ui-list-card></li>
            }
          </ul>
          <ui-pager class="dp-pager" [page]="page().page" [hasMore]="page().page < page().pageCount" [lastPage]="page().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="sizes" (first)="list.go(1)" (prev)="list.go(page().page - 1)" (next)="list.go(page().page + 1)"
            (last)="list.go(page().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
          }

          <section class="dp-section" aria-labelledby="job-sites">
            <h2 class="dp-section-title" id="job-sites">{{ i18n.t('Other official job sites') }}</h2>
            <p class="dp-section-note">{{ i18n.t('We cannot list these jobs yet. Look on the official sites.') }}</p>
            <ul class="sites">
              @for (s of b.sites; track s.url) {
                <li><a [href]="s.url" target="_blank" rel="noopener">{{ text(s.name) }}<svg lucideArrowUpRight aria-hidden="true"></svg><span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span></a><span>{{ text(s.about) }}</span></li>
              }
            </ul>
          </section>
          @if (stale(); as names) {
            <ui-notice class="dp-notice" tone="muted">{{ i18n.tf('We could not read these official pages for a day or more, so something new may be missing: {names}', { names }) }}</ui-notice>
          }
          <ui-source-note class="note" [asOf]="checked()" [asOfLabel]="i18n.t('Checked')" [sources]="sources()"
            [coverage]="i18n.t('We list the dates and links from the official pages. NammaTN is not a government office and takes no applications. The official notice decides the age, qualification, reservation and last date.')" />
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
    .lead { margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .lead a { color: var(--text-brand); font-weight: 600; }
    .views { margin-top: var(--ds-space-sm); align-self: flex-start; }
    .none { margin: var(--ds-space-lg) 0; color: var(--text-secondary); }
    .when { display: flex; align-items: center; gap: var(--ds-space-xs); margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary); }
    .when svg { flex: none; width: 1rem; height: 1rem; color: var(--text-muted); }
    .when.soon, .when.soon svg { color: var(--status-critical-fg); }
    .also { margin: 0.15rem 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .acts { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); margin: var(--ds-space-sm) 0 0; }
    .sites { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm); grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr)); }
    .sites li { display: flex; flex-direction: column; gap: 0.1rem; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .sites a { display: inline-flex; align-items: center; gap: 0.25rem; align-self: flex-start; font-size: var(--ds-text-body); font-weight: 600; color: var(--text-brand); }
    .sites svg { flex: none; width: 0.9rem; height: 0.9rem; }
    .note { margin-top: var(--ds-space-lg); }
  `],
})
export class JobsComponent implements OnInit {
  private readonly jobs = inject(JobsService);
  private readonly answers = inject(BenefitsService);
  private readonly stats = inject(VisitStatsService);
  private readonly meta = inject(MetaService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectJobsI18n();
  readonly dayText = dayText;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly name = (j: JobRow) => jobName(j, this.i18n);
  /** Names the posts that fit best first, as they are listed below it. */
  readonly heading = (m: JobMatch) => jobName(this.answered() && m.posts.length ? { ...m.job, posts: m.posts.map((p) => p.post.name) } : m.job, this.i18n);
  readonly subtitle = (j: JobRow) => jobSubtitle(j, this.i18n);
  readonly place = (j: JobRow) => placeText(j, this.i18n);
  readonly last = (j: JobRow) => lastDateText(j, this.i18n);
  readonly left = (j: JobRow) => leftText(this.today(), j, this.i18n);
  readonly ahead = (j: JobRow) => aheadText(this.today(), j, this.i18n);
  readonly soon = (j: JobRow) => (daysLeft(this.today(), j) ?? 9) <= 1;
  readonly link = (j: JobRow) => (this.i18n.lang() === 'ta' && j.urlLocal) || j.url;
  readonly sizes = [24, 48, 96] as const;

  readonly state = signal<AsyncState>('loading');
  readonly board = signal<JobBoard | null>(null);
  readonly asking = signal(false);
  readonly first = signal('');
  readonly answered = computed(() => this.answers.answered(this.board()?.questions ?? []));
  readonly placeOfJob = placeOfJob;
  readonly badge: Record<Place, 'resolved' | 'pending' | 'outline'> = { own: 'resolved', any: 'resolved', check: 'pending', no: 'outline' };
  readonly said: Record<Place, string> = { own: 'For your degree or course', any: 'You may apply', check: 'To check', no: 'Does not fit' };
  readonly list = urlListState({ q: '', kind: '', sort: '', view: '', fit: '' }, { pageSize: 24, pageSizes: this.sizes, keepScroll: true });
  readonly slug = toSignal(this.route.paramMap.pipe(map((p) => p.get('district') ?? '')), { initialValue: '' });

  readonly view = computed(() => (this.list.get('view') === 'ahead' ? 'ahead' : 'open'));
  private readonly today = computed(() => this.board()?.now.slice(0, 10) ?? '');
  readonly districts = computed(() =>
    (this.board()?.sources ?? []).flatMap((s) => (s.districtSlug ? [{ slug: s.districtSlug, label: this.districtName(s.districtSlug) }] : []))
      .sort((a, b) => a.label.localeCompare(b.label, this.i18n.lang())));
  /** The district of the page, to follow it. */
  readonly followed = computed(() => (this.slug() && this.state() === 'ready' ? districtRef(englishName(this.slug())) : null));
  readonly title = computed(() => {
    const slug = this.slug();
    return slug && this.state() !== 'empty' ? this.i18n.tf('Government jobs in {district} district', { district: this.districtName(slug) }) : this.i18n.t('Government jobs open now');
  });

  /** On a district's page: its jobs first, then those open to everyone. */
  readonly open = computed(() => {
    const all = this.board()?.open ?? [];
    const slug = this.slug();
    return slug ? [...all.filter((j) => j.districtSlug === slug), ...all.filter((j) => !j.districtSlug)] : all;
  });
  readonly ownOpen = computed(() => this.open().filter((j) => j.districtSlug === this.slug()).length);
  readonly endingSoon = computed(() => this.open().filter((j) => (daysLeft(this.today(), j) ?? 99) <= 7).length);
  readonly fresh = computed(() => this.open().filter((j) => j.new).length);

  private readonly searched = computed(() => {
    const q = this.list.get('q').trim().toLowerCase();
    return (this.view() === 'ahead' ? (this.board()?.ahead ?? []) : this.open()).filter((j) => matches(j, q));
  });
  readonly kinds = computed(() => {
    const rows = this.searched();
    return [
      { value: 'all', label: this.i18n.t('All kinds'), count: rows.length },
      ...(this.board()?.groups ?? []).map((g) => ({ value: g.key, label: this.text(g.name), count: rows.filter((j) => j.group === g.key).length }))
        .filter((g) => g.count || g.value === this.list.get('kind')),
    ];
  });
  /** With each notice's posts and, once there are answers, how well they fit. */
  private readonly matched = computed<JobMatch[]>(() => {
    const kind = this.view() === 'open' ? this.list.get('kind') : '';
    const a = this.answered() ? this.answers.answers() : null;
    return this.searched().filter((j) => !kind || j.group === kind).map((j) => matchJob(j, a, this.board()?.questions ?? []));
  });
  /** With answers only the jobs a person may apply for are shown, until they ask for the others. */
  readonly fitPicked = computed(() => (this.answered() && this.view() === 'open' ? this.list.get('fit') || 'may' : ''));
  readonly fits = computed(() => {
    const rows = this.matched();
    return [
      { value: 'may', label: this.i18n.t('You may apply'), count: rows.filter((m) => m.verdict === 'may').length },
      ...(['own', 'check', 'no'] as const).map((v) => ({ value: v, label: this.i18n.t(this.said[v]), count: rows.filter((m) => placeOfJob(m) === v).length })),
      { value: 'all', label: this.i18n.t('Any fit'), count: rows.length },
    ];
  });
  readonly page = computed(() => {
    const fit = this.fitPicked();
    const rows = this.matched().filter((m) => !fit || fit === 'all' || m.verdict === fit || placeOfJob(m) === fit);
    if (this.view() === 'open') {
      if (this.list.get('sort') === 'new') rows.sort((a, b) => (b.job.posted ?? '').localeCompare(a.job.posted ?? ''));
      else if (this.answered() && this.list.get('sort') !== 'date') rows.sort(byFit);
    }
    return pageSlice(rows, this.list.page(), this.list.pageSize());
  });

  /** The pages this list is read from: the district's own, else the boards'. */
  readonly sources = computed(() => {
    const slug = this.slug();
    return (this.board()?.sources ?? []).filter((s) => !s.districtSlug || s.districtSlug === slug).map((s) => ({ label: this.text(s.name), href: s.url }));
  });
  private readonly nowMs = computed(() => Date.parse(`${this.board()?.now}:00+05:30`));
  readonly stale = computed(() => {
    const slug = this.slug();
    const old = staleSources(this.board()?.sources ?? [], this.nowMs()).filter((s) => !slug || !s.districtSlug || s.districtSlug === slug);
    return old.map((s) => this.text(s.name)).join(', ');
  });
  readonly checked = computed(() => {
    const read = (this.board()?.sources ?? []).filter((s) => s.readAt && (!this.slug() || s.districtSlug === this.slug())).map((s) => Date.parse(s.readAt!));
    if (!read.length) return '';
    const at = new Date(Math.max(...read) + 330 * 60_000).toISOString();
    return `${dayText(at.slice(0, 10), this.i18n)}, ${clockText(at.slice(11, 16), this.i18n)}`;
  });

  ngOnInit(): void {
    this.load();
    this.route.paramMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe(() => this.settle());
  }

  load(): void {
    this.state.set('loading');
    this.jobs.board().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (b) => { this.board.set(b); this.settle(); },
      error: () => this.state.set('error'),
    });
  }

  finish(): void {
    // Counted for /jobs as a whole: the page of a district would name the visitor's choice.
    this.stats.action('Finish the jobs finder', '/jobs');
    this.asking.set(false);
  }

  ask(key: string): void {
    this.first.set(key);
    this.asking.set(true);
  }

  restart(): void {
    this.answers.clear(this.board()?.questions ?? []);
    this.ask('');
  }

  toDistrict(slug: string): void {
    void this.router.navigate(slug ? ['/jobs', slug] : ['/jobs'], { queryParamsHandling: 'merge', queryParams: { page: null } });
  }

  private districtName(slug: string): string {
    return this.i18n.t(englishName(slug));
  }

  private settle(): void {
    const slug = this.slug();
    const b = this.board();
    const known = !slug || !b || b.sources.some((s) => s.districtSlug === slug);
    if (b) this.state.set(known ? 'ready' : 'empty');
    this.meta.set(jobsMeta(slug && known ? { slug, name: this.districtName(slug) } : null, this.i18n));
    if (!known) this.meta.noindex();
  }
}
