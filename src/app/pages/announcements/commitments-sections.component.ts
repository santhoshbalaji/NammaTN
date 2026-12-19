import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { LucideArrowUpRight, LucideInfo, LucideSearch } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import type { Commitment, CommitmentEvidence } from '../../core/announcements/announcements.models';
import { DELIVERY_STAGES, countByStage, latestSteps, stageDef, stageIndex } from '../../core/announcements/delivery-stages';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice } from '../../ui/list-query';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';

/** Shared formatting for the commitment sections. */
function fmtDate(v: string | undefined, ta: boolean, year = true): string {
  if (!v) return '';
  return new Intl.DateTimeFormat(ta ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', ...(year ? { year: 'numeric' } : {}), timeZone: 'UTC' })
    .format(new Date(`${v}T00:00:00Z`));
}

/**
 * Overview: where every pledge stands (furthest official step), the newest
 * official steps, where the government's version differs from the pledge, and
 * entry points to the budget and scheme registers. No score or grade.
 */
@Component({
  selector: 'app-commitments-overview',
  imports: [HlmCard, HlmButton, HlmBadge, LucideArrowUpRight, LucideInfo],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './commitments-sections.css',
  template: `
    <div class="cm">
      <div class="cm-pair">
        <section hlmCard class="cm-card" aria-labelledby="cm-stand-h">
          <div class="cm-head">
            <h2 id="cm-stand-h" class="cm-h2">{{ i18n.tf('Where the {n} pledges stand', { n: commitments().length }) }}</h2>
            <span class="cm-note">{{ i18n.t('furthest official step') }}</span>
          </div>
          <p class="cm-big"><strong>{{ withStep() }}</strong> <span>/ {{ commitments().length }}</span>
            <span class="cm-big-txt">{{ i18n.tf('pledges have at least one official step. {n} are being delivered.', { n: counts().delivering }) }}</span></p>
          <div class="cm-stackbar" role="img" [attr.aria-label]="barLabel()">
            @for (s of stages(); track s.key) { <span [style.width.%]="s.pct" [style.background]="s.color"></span> }
          </div>
          <ul class="cm-legend">
            @for (s of stages(); track s.key) {
              <li>
                <button hlmBtn variant="ghost" size="sm" type="button" class="cm-legend-btn" (click)="openStage.emit(s.key)"
                  [attr.aria-label]="i18n.tf('Show the {n} pledges at {stage}', { n: s.n, stage: s.name })">
                  <i [style.background]="s.color" aria-hidden="true"></i><span>{{ s.name }}</span><b>{{ s.n }}</b>
                </button>
              </li>
            }
          </ul>
          <p class="cm-meaning"><svg lucideInfo aria-hidden="true"></svg>{{ i18n.t('This is not a score. A stage is the latest step we can prove with an official document: a G.O., the Gazette, an Assembly statement, the budget or a government press release. Until we find one, a pledge stays at “Pledged”.') }}</p>
        </section>

        <section hlmCard class="cm-card" aria-labelledby="cm-latest-h">
          <div class="cm-head">
            <h2 id="cm-latest-h" class="cm-h2">{{ i18n.t('Latest official steps') }}</h2>
            <button hlmBtn variant="outline" size="sm" type="button" (click)="openStage.emit('')">{{ i18n.t('All pledges') }}</button>
          </div>
          <ul class="cm-feed">
            @for (x of latest(); track x.e.id) {
              <li>
                <time [attr.datetime]="x.e.date">{{ date(x.e.date, false) }}</time>
                <div>
                  <b>{{ x.c.title }}</b>
                  <span class="cm-note">{{ x.e.summary }}</span>
                  <span class="cm-feed-foot">
                    <span hlmBadge variant="outline" class="cm-stage"><i [style.background]="stageColor(x.e.stage)" aria-hidden="true"></i>{{ stageName(x.e.stage) }}</span>
                    <a class="cm-ext" [href]="x.e.url" target="_blank" rel="noopener">{{ x.e.publisher }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
                  </span>
                </div>
              </li>
            } @empty {
              <li class="cm-note">{{ i18n.t('No official step has been recorded yet.') }}</li>
            }
          </ul>
        </section>
      </div>

      @if (differs().length) {
        <section hlmCard class="cm-card" aria-labelledby="cm-diff-h">
          <div class="cm-head">
            <h2 id="cm-diff-h" class="cm-h2">{{ i18n.t("Where the government's version differs from the pledge") }}</h2>
            <span class="cm-note">{{ i18n.t('official terms, from the order or statement') }}</span>
          </div>
          <ul class="cm-diffs">
            @for (c of differs(); track c.id) {
              <li>
                <span hlmBadge variant="outline" class="cm-stage"><i [style.background]="stageColor(c.stage)" aria-hidden="true"></i>{{ stageName(c.stage) }}</span>
                <dl>
                  <dt>{{ i18n.t('Pledge') }}</dt><dd>{{ c.title }}</dd>
                  <dt>{{ i18n.t('Official') }}</dt><dd>{{ c.govVersion }}</dd>
                </dl>
                @if (c.govVersionUrl) { <a class="cm-ext" [href]="c.govVersionUrl" target="_blank" rel="noopener">{{ i18n.t('Source') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a> }
              </li>
            }
          </ul>
        </section>
      }

      <div class="cm-trio">
        <section hlmCard class="cm-card">
          <span class="cm-kicker">{{ i18n.tf('Budget {year}', { year: year() }) }}</span>
          <strong class="cm-num">{{ budgetCount() }}</strong>
          <p class="cm-note">{{ i18n.tf('announcements in the {year} budget speech. {n} have money in this year’s budget.', { year: year(), n: provisionCount() }) }}
            @if (budgetStepCount()) { {{ i18n.tf('{n} have an official step since the speech.', { n: budgetStepCount() }) }} }</p>
          <button hlmBtn variant="outline" size="sm" type="button" (click)="openTab.emit('budget')">{{ i18n.t('Browse announcements') }}</button>
        </section>
        <section hlmCard class="cm-card">
          <span class="cm-kicker">{{ i18n.t('Schemes') }}</span>
          <strong class="cm-num">{{ schemeCount() }}</strong>
          <p class="cm-note">{{ i18n.tf('major ongoing schemes in the Citizen Budget {year}, with this year’s allocation.', { year: year() }) }}</p>
          <button hlmBtn variant="outline" size="sm" type="button" (click)="openTab.emit('scheme')">{{ i18n.t('Browse schemes') }}</button>
        </section>
        <section hlmCard class="cm-card">
          <span class="cm-kicker">{{ i18n.t('How we track') }}</span>
          <p class="cm-note">{{ i18n.t('Only government documents count as a step. News reports are never used as evidence, and the party manifesto is used only for the pledge itself.') }}</p>
          <button hlmBtn variant="outline" size="sm" type="button" (click)="openTab.emit('sources')">{{ i18n.t('Sources and method') }}</button>
        </section>
      </div>
    </div>
  `,
})
export class CommitmentsOverviewComponent {
  readonly i18n = injectDashboardI18n();
  readonly commitments = input.required<Commitment[]>();
  readonly year = input('');
  readonly budgetCount = input(0);
  readonly provisionCount = input(0);
  readonly budgetStepCount = input(0);
  readonly schemeCount = input(0);
  readonly openStage = output<string>();
  readonly openTab = output<string>();

  private readonly ta = () => this.i18n.lang() === 'ta';
  readonly counts = computed(() => countByStage(this.commitments()));
  readonly withStep = computed(() => this.commitments().length - this.counts().pledged);
  readonly stages = computed(() => {
    const total = Math.max(1, this.commitments().length);
    return DELIVERY_STAGES.map((s) => ({ key: s.key, color: s.color, name: this.ta() ? s.labelTa : s.label, n: this.counts()[s.key], pct: (this.counts()[s.key] * 100) / total }));
  });
  readonly barLabel = computed(() => this.stages().map((s) => `${s.name} ${s.n}`).join(', '));
  readonly latest = computed(() => latestSteps(this.commitments(), 5));
  /** Pledges whose official terms differ, furthest stage first. */
  readonly differs = computed(() => this.commitments().filter((c) => c.govVersion && c.stage !== 'pledged')
    .sort((a, b) => stageIndex(b.stage) - stageIndex(a.stage)).slice(0, 6));

  date = (v: string, year = true) => fmtDate(v, this.ta(), year);
  stageName = (k?: string) => (this.ta() ? stageDef(k).labelTa : stageDef(k).label);
  stageColor = (k?: string) => stageDef(k).color;
}

/**
 * Pledges: every pledge in one list, filterable by stage, department and
 * search, each with its stages, the government's version, the latest
 * official step and the full dated timeline.
 */
@Component({
  selector: 'app-commitments-pledges',
  imports: [HlmBadge, HlmButton, HlmCollapsibleImports, LucideArrowUpRight, LucideSearch, FilterChipsComponent, InputDirective,
    ListCardComponent, PagerComponent, SelectDirective],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './commitments-sections.css',
  template: `
    <div class="cm">
      <p class="cm-meaning">{{ i18n.t('Every pledge from the 2026 manifesto, with each official step the government has taken since. A step counts only with a dated government document.') }}</p>
      <div class="cm-tools">
        <div class="cm-search">
          <svg lucideSearch class="cm-search-icon" aria-hidden="true"></svg>
          <input hlmInput type="search" class="cm-search-input" [value]="q()" (input)="qChange.emit($any($event.target).value)"
            [placeholder]="i18n.t('Search pledges or departments…')" [attr.aria-label]="i18n.t('Search pledges')" />
        </div>
        <label class="cm-field"><span>{{ i18n.t('Department') }}</span>
          <select hlmSelect (change)="departmentChange.emit($any($event.target).value)">
            <option value="" [selected]="!department()">{{ i18n.t('All departments') }}</option>
            @for (d of departments(); track d.slug) { <option [value]="d.slug" [selected]="d.slug === department()">{{ d.name }}</option> }
          </select>
        </label>
      </div>
      <ui-filter-chips controlled wrap [options]="chips()" [value]="stage() || 'all'" [ariaLabel]="i18n.t('Filter by stage')"
        (picked)="stageChange.emit($event === 'all' || $event === stage() ? '' : $event)" />
      <p class="cm-note" aria-live="polite">{{ i18n.tf('{n} of {total} pledges · furthest along first', { n: filtered().length, total: commitments().length }) }}</p>

      @if (view().total) {
        <ul class="cm-plist">
          @for (c of view().items; track c.id) {
            <li>
              <ui-list-card [level]="3" [title]="c.title" [description]="(c.departmentName || c.departmentSlug) + ' · ' + i18n.t('from the party manifesto')">
                <ng-container badges>
                  <span hlmBadge variant="outline" class="cm-stage"><i [style.background]="stageColor(c.stage)" aria-hidden="true"></i>{{ stageName(c.stage) }}</span>
                  @if (c.stagePartial) { <span hlmBadge variant="pending">{{ i18n.t('Covers part of the pledge') }}</span> }
                </ng-container>
                <div class="cm-steps" role="img" [attr.aria-label]="i18n.tf('Stage {k} of 6: {stage}', { k: idx(c.stage) + 1, stage: stageName(c.stage) })">
                  @for (s of stageKeys; track s; let i = $index) {
                    <span class="cm-step" [class.is-on]="i <= idx(c.stage)" [class.is-now]="i === idx(c.stage)">
                      <i [style.background]="i <= idx(c.stage) ? stageColor(c.stage) : null"></i><em>{{ stageName(s) }}</em>
                    </span>
                  }
                </div>
                @if (c.govVersion) {
                  <p class="cm-gov"><b>{{ i18n.t("Government's version") }}:</b> {{ c.govVersion }}
                    @if (c.govVersionUrl) { <a class="cm-ext" [href]="c.govVersionUrl" target="_blank" rel="noopener">{{ i18n.t('Source') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a> }
                  </p>
                }
                @if (last(c); as e) {
                  <div class="cm-latest">
                    <span class="cm-note">{{ i18n.tf('Latest official step · {date}', { date: date(e.date) }) }}</span>
                    <span>{{ e.summary }}</span>
                    <a class="cm-ext" [href]="e.url" target="_blank" rel="noopener">{{ e.publisher }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
                  </div>
                } @else {
                  <p class="cm-latest cm-note">{{ i18n.t('No official step found yet. We look for press releases, Government Orders and Gazette notices.') }}</p>
                }
                @if ((c.evidence?.length ?? 0) > 1) {
                  <hlm-collapsible class="cm-more">
                    <button hlmCollapsibleTrigger hlmBtn variant="ghost" size="xs" type="button" class="cm-more-btn">{{ i18n.tf('All {n} official steps', { n: c.evidence!.length }) }}</button>
                    <hlm-collapsible-content>
                      <ol class="cm-timeline">
                        @for (e of c.evidence; track e.id) {
                          <li><b>{{ stageName(e.stage) }} · {{ date(e.date) }}</b>@if (e.coverage === 'partial') { <span class="cm-note"> · {{ i18n.t('part of the pledge') }}</span> }
                            <span>{{ e.summary }}</span>
                            <a class="cm-ext" [href]="e.url" target="_blank" rel="noopener">{{ e.publisher }} <svg lucideArrowUpRight aria-hidden="true"></svg></a></li>
                        }
                      </ol>
                    </hlm-collapsible-content>
                  </hlm-collapsible>
                }
                <ng-container meta>
                  @if (c.sourceUrl) { <a class="cm-ext" [href]="c.sourceUrl" target="_blank" rel="noopener">{{ i18n.t('The pledge (party manifesto)') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a> }
                </ng-container>
              </ui-list-card>
            </li>
          }
        </ul>
        @if (view().pageCount > 1 || pageSize() !== pageSizes()[0]) {
          <ui-pager class="cm-pager" [page]="view().page" [hasMore]="view().page < view().pageCount" [lastPage]="view().pageCount"
            [pageSize]="pageSize()" [pageSizes]="pageSizes()" [sizeLabel]="i18n.t('Pledges per page')"
            (first)="pageChange.emit(1)" (prev)="pageChange.emit(view().page - 1)" (next)="pageChange.emit(view().page + 1)"
            (last)="pageChange.emit(view().pageCount)" (pageSizeChange)="pageSizeChange.emit($event)" />
        }
      } @else {
        <p class="cm-note">{{ i18n.t('No pledge matches these filters.') }}</p>
      }
    </div>
  `,
})
export class CommitmentsPledgesComponent {
  readonly i18n = injectDashboardI18n();
  readonly commitments = input.required<Commitment[]>();
  readonly stage = input('');
  readonly department = input('');
  readonly q = input('');
  readonly page = input(1);
  readonly pageSize = input(12);
  readonly pageSizes = input<readonly number[]>([12, 24, 48]);
  readonly stageChange = output<string>();
  readonly departmentChange = output<string>();
  readonly qChange = output<string>();
  readonly pageChange = output<number>();
  readonly pageSizeChange = output<number>();

  readonly stageKeys = DELIVERY_STAGES.map((s) => s.key);
  private readonly ta = () => this.i18n.lang() === 'ta';

  readonly departments = computed(() => {
    const m = new Map<string, string>();
    for (const c of this.commitments()) m.set(c.departmentSlug, c.departmentName || c.departmentSlug);
    return [...m].map(([slug, name]) => ({ slug, name })).sort((a, b) => a.name.localeCompare(b.name));
  });
  /** Search + department first; stage chips count over that. */
  private readonly base = computed(() => {
    const q = this.q().trim().toLowerCase();
    const d = this.department();
    return this.commitments().filter((c) => (!d || c.departmentSlug === d)
      && (!q || `${c.title} ${c.description ?? ''} ${c.departmentName ?? ''} ${c.govVersion ?? ''}`.toLowerCase().includes(q)));
  });
  readonly filtered = computed(() => {
    const s = this.stage();
    return this.base().filter((c) => !s || (c.stage ?? 'pledged') === s);
  });
  readonly chips = computed<FilterChipOption[]>(() => {
    const counts = countByStage(this.base());
    return [
      { value: 'all', label: this.i18n.t('All'), count: this.base().length },
      ...DELIVERY_STAGES.map((s) => ({ value: s.key, label: this.ta() ? s.labelTa : s.label, count: counts[s.key] })),
    ];
  });
  readonly view = computed(() => pageSlice(this.filtered(), this.page(), this.pageSize()));

  idx = (k?: string) => stageIndex(k);
  date = (v: string) => fmtDate(v, this.ta());
  stageName = (k?: string) => (this.ta() ? stageDef(k).labelTa : stageDef(k).label);
  stageColor = (k?: string) => stageDef(k).color;
  last = (c: Commitment): CommitmentEvidence | null => c.evidence?.at(-1) ?? null;
}
