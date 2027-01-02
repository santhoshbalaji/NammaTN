import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { LucideArrowUpRight, LucideCalendarClock, LucideLandmark } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { BenefitsService } from '../../core/benefits/benefits.service';
import type { Career, CareerBook } from '../../core/careers/careers.models';
import { type Place, type PostMatch, better, matchPost, placeOf } from '../../core/jobs/job-match';
import { dayText, localText } from '../../shared/area/dam-text';
import { DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { FilterChipsComponent } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { RuleListComponent } from '../benefits/rule-list.component';
import { payText } from '../jobs/job-text';
import { injectExamsI18n } from './exams.i18n';

interface Row {
  career: Career;
  match: PostMatch;
  place: Place;
}

/**
 * Every post that government bodies recruit, open now or not. With answers,
 * those a person may apply for: first the ones for their own degree or course,
 * then the ones open to many; the rest is one tap away, each with the reason.
 */
@Component({
  selector: 'app-career-list',
  imports: [HlmBadge, HlmButton, DirectoryToolbarComponent, ResultCountComponent, FilterChipsComponent, ListCardComponent, PagerComponent, SelectDirective, RuleListComponent, LucideArrowUpRight, LucideCalendarClock, LucideLandmark],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (answered()) {
      <ui-filter-chips class="dp-chips" controlled [options]="places()" [value]="place()" [ariaLabel]="i18n.t('How well it fits')" (picked)="list.setFilters({ fit: $event === 'may' ? '' : $event })" />
      <p class="lead">{{ i18n.t(notes[place()]) }}@if (ownToCheck(); as n) { {{ i18n.tf('Posts that name your degree or course, with something left for you to check in the notice: {n}. See “To check”.', { n }) }} }</p>
    }
    <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })"
      [placeholder]="i18n.t('Post, degree or office: MBBS, civil')" [searchLabel]="i18n.t('Search posts')">
      <select hlmSelect [attr.aria-label]="i18n.t('Kind of work')" (change)="list.setFilters({ work: $any($event.target).value })">
        <option value="">{{ i18n.t('All kinds') }}</option>
        @for (g of groups(); track g.key) { <option [value]="g.key" [selected]="g.key === list.get('work')">{{ text(g.name) }} ({{ g.count }})</option> }
      </select>
      <select hlmSelect [attr.aria-label]="i18n.t('Who recruits')" (change)="list.setFilters({ by: $any($event.target).value })">
        <option value="">{{ i18n.t('State and Union') }}</option>
        <option value="state" [selected]="list.get('by') === 'state'">{{ i18n.t('Tamil Nadu Government') }}</option>
        <option value="union" [selected]="list.get('by') === 'union'">{{ i18n.t('Union Government') }}</option>
      </select>
    </ui-directory-toolbar>
    @if (page().total) {
      <ui-result-count class="dp-count" [start]="page().start" [end]="page().end" [total]="page().total" [noun]="i18n.t('kinds of post')" />
    } @else {
      <p class="lead" role="status">{{ i18n.t('No post matches. Try another word, or look under “To check”.') }}</p>
    }
    <ul class="dp-grid" data-grid="people">
      @for (r of page().items; track r.career.id) {
        @let c = r.career;
        <li><ui-list-card dense fullDescription [title]="text(c.name)" [description]="text(c.department)">
          <ng-container badges>
            @if (answered()) { <span hlmBadge [variant]="badge[r.place]">{{ i18n.t(said[r.place]) }}</span> }
            @if (c.until) { <span hlmBadge variant="brand">{{ i18n.t('Open now') }}</span> }
            @if (c.contract) { <span hlmBadge variant="outline">{{ i18n.t('Contract or temporary') }}</span> }
          </ng-container>
          <ng-container meta><span><svg lucideLandmark aria-hidden="true"></svg>{{ board(c) }}</span></ng-container>
          @if (c.until) { <p class="when"><svg lucideCalendarClock aria-hidden="true"></svg>{{ i18n.tf('You can apply until {day}', { day: dayText(c.until, i18n, true) }) }}</p> }
          @if (pay(c, i18n); as p) { <p class="small">{{ p }}</p> }
          <app-rule-list compact [rules]="r.match.rules" />
          @if (c.selection; as s) { <p class="small">{{ i18n.tf('How people are chosen: {way}', { way: text(s) }) }}</p> }
          @if (old(c)) { <p class="small"><strong>{{ i18n.tf('This rule is from {year} and may have changed.', { year: c.source.day.slice(0, 4) }) }}</strong></p> }
          <p class="acts">
            <a hlmBtn variant="outline" size="sm" [href]="c.source.url" target="_blank" rel="noopener" [attr.aria-label]="i18n.t('Official notice') + ': ' + text(c.name) + ' (' + i18n.t('opens in a new tab') + ')'">
              {{ i18n.tf('Official notice, {year}', { year: c.source.day.slice(0, 4) }) }}<svg lucideArrowUpRight class="h-4 w-4" aria-hidden="true"></svg>
            </a>
          </p>
        </ui-list-card></li>
      }
    </ul>
    <ui-pager class="dp-pager" [page]="page().page" [hasMore]="page().page < page().pageCount" [lastPage]="page().pageCount" [pageSize]="list.pageSize()" [pageSizes]="sizes"
      (first)="list.go(1)" (prev)="list.go(page().page - 1)" (next)="list.go(page().page + 1)" (last)="list.go(page().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
  `,
  styles: [`
    :host { display: block; }
    .lead { margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .when { display: flex; align-items: flex-start; gap: 0.35rem; margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); font-weight: 600; }
    .when svg { flex: none; width: 0.95rem; height: 0.95rem; margin-top: 0.15rem; }
    .small { margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .acts { margin: var(--ds-space-sm) 0 0; }
  `],
})
export class CareerListComponent {
  private readonly answers = inject(BenefitsService);
  readonly i18n = injectExamsI18n();
  readonly dayText = dayText;
  readonly pay = payText;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly sizes = [24, 48, 96] as const;
  readonly badge: Record<Place, 'resolved' | 'pending' | 'outline'> = { own: 'resolved', any: 'resolved', check: 'pending', no: 'outline' };
  readonly said: Record<Place, string> = { own: 'For your degree or course', any: 'You may apply', check: 'To check', no: 'Does not fit' };
  readonly notes: Record<Place | 'may', string> = {
    may: 'Posts for your own degree or course come first, then those open to many. Most are not open now: see what they ask for and follow the official site.',
    own: 'These posts ask for your degree or course by name.',
    any: 'These posts take any degree, or ask for less than you have.',
    check: 'You skipped a question, or the rule leaves something open. Read the official notice.',
    no: 'The reason is on each. Age limits are higher for persons with a disability, ex-servicemen and destitute widows.',
  };

  readonly book = input.required<CareerBook>();
  readonly list = urlListState({ q: '', work: '', by: '', fit: '' }, { pageSize: 24, pageSizes: this.sizes, keepScroll: true });
  readonly answered = computed(() => this.answers.answered(this.book().questions));
  readonly place = computed<Place | 'may'>(() => {
    const fit = this.list.get('fit');
    return fit in this.said ? (fit as Place) : 'may';
  });

  private readonly boards = computed(() => new Map(this.book().boards.map((b) => [b.key, b])));
  /** What each post can be found by: also the names of the degrees and courses it takes. */
  private readonly words = computed(() => {
    const names = new Map(this.book().questions.flatMap((q) => (q.options ?? []).map((o) => [`${q.key}:${o.value}`, `${o.label.en} ${o.label.ta}`] as const)));
    return new Map(this.book().careers.map((c) => {
      const codes = (c.routes ?? []).flatMap((r) => (['ug', 'pg', 'phd', 'speciality', 'training', 'with'] as const).flatMap((k) => (r[k] ?? []).map((v) => names.get(`${k === 'with' ? 'training' : k}:${v}`) ?? '')));
      const b = this.boards().get(c.board);
      const said = [c.name, c.department, b?.name, ...(c.routes ?? []).map((r) => r.text)].flatMap((t) => (t ? [t.en, t.ta] : []));
      return [c.id, [...said, ...codes].join(' ').toLowerCase().replaceAll('.', '')];
    }));
  });
  private readonly rows = computed<Row[]>(() => {
    const a = this.answered() ? this.answers.answers() : null;
    const qs = this.book().questions;
    const rows = this.book().careers.map((career) => {
      const match = matchPost(career, a, qs);
      return { career, match, place: placeOf(match) };
    });
    // Open now first among equals.
    return a ? rows.sort((x, y) => better(x.match, y.match) || Number(!!y.career.until) - Number(!!x.career.until)) : rows;
  });
  private readonly searched = computed(() => {
    const words = this.list.get('q').trim().toLowerCase().replaceAll('.', '').split(/\s+/).filter(Boolean);
    const by = this.list.get('by');
    return this.rows().filter(({ career: c }) =>
      (!by || (by === 'union') === !!this.boards().get(c.board)?.union) && words.every((w) => this.words().get(c.id)!.includes(w)));
  });
  private readonly placed = computed(() => {
    const at = this.place();
    return !this.answered() ? this.searched() : this.searched().filter((r) => (at === 'may' ? r.place === 'own' || r.place === 'any' : r.place === at));
  });
  readonly groups = computed(() => this.book().groups.map((g) => ({ ...g, count: this.placed().filter((r) => r.career.group === g.key).length })).filter((g) => g.count || g.key === this.list.get('work')));
  readonly places = computed(() => {
    const work = this.list.get('work');
    const n = (...ps: Place[]) => this.searched().filter((r) => ps.includes(r.place) && (!work || r.career.group === work)).length;
    return [
      { value: 'may', label: this.i18n.t('You may apply'), count: n('own', 'any') },
      { value: 'own', label: this.i18n.t('For your degree or course'), count: n('own') },
      { value: 'any', label: this.i18n.t('Open to many'), count: n('any') },
      { value: 'check', label: this.i18n.t('To check'), count: n('check') },
      { value: 'no', label: this.i18n.t('Does not fit'), count: n('no') },
    ];
  });
  /** On the first two lists: what else names the person's degree, one tap away. */
  readonly ownToCheck = computed(() => (['may', 'own'].includes(this.place()) ? this.searched().filter((r) => r.place === 'check' && r.match.close >= 2).length : 0));
  readonly page = computed(() => {
    const work = this.list.get('work');
    return pageSlice(this.placed().filter((r) => !work || r.career.group === work), this.list.page(), this.list.pageSize());
  });

  /** Nobody was recruited by a newer notice for three years or more. */
  readonly old = (c: Career) => Number(this.book().checked.slice(0, 4)) - Number(c.source.day.slice(0, 4)) >= 3;
  board(c: Career): string {
    const b = this.boards().get(c.board);
    return b ? this.text(b.name) : '';
  }
}
