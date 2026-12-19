import { Component, OnInit, booleanAttribute, computed, inject, input, signal, ChangeDetectionStrategy } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { LucideAward, LucideFlame, LucideLock } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PageComponent } from '../../ui/page.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { ReputationService } from '../../core/reputation/reputation.service';
import { ContributorRow, Reputation } from '../../core/reputation/reputation.models';
import { IssueService } from '../../core/issues/issue.service';
import { Issue } from '../../core/issues/issue.models';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * "My Contributions" — surfaces the citizen's civic reputation that the backend
 * already computes but the app barely showed: level + progress, lifetime stats, an
 * activity streak, earned + locked badges, recent reports, and an opt-in Top
 * Contributors leaderboard. Built to make repeat reporting feel rewarding.
 */
const FOLLOW_SIZES = [10, 25, 50] as const;

@Component({
  selector: 'app-contributions',
  imports: [
    DecimalPipe, RouterLink, IssueStatusBadgeComponent, PageComponent, PageHeaderComponent, StatTileComponent, ListCardComponent,
    AsyncComponent, PagerComponent, DataTableComponent, DataTableCellDirective, HlmButton, HlmBadge, HlmCard, HlmCheckbox,
    HlmProgress, HlmProgressIndicator, LucideAward, LucideFlame, LucideLock,
  ],
  template: `
    <ui-page width="narrow">
      @if (!embedded()) {
        <ui-page-header class="page-head" [title]="i18n.t('My contributions')"
          [description]="i18n.t('Your civic impact on NammaTN — reports, verifications and the difference they make.')" />
      }

      <ui-async [state]="repState()" skeleton="cards" [skeletonRows]="3"
        [errorText]="i18n.t('Could not load your contributions.')" (retry)="loadRep()">
        @if (rep(); as r) {
          <!-- Level + progress -->
          <section hlmCard class="level-card" [attr.aria-label]="i18n.t('Level')">
            <div class="level-top">
              <div class="level-text">
                <span class="level-name">{{ r.level }}</span>
                <span hlmBadge variant="brand">{{ r.points | number }} {{ i18n.t('points') }}</span>
              </div>
              @if (r.stats?.currentStreak) {
                <span hlmBadge variant="pending" [title]="i18n.t('Consecutive days with civic activity')">
                  <svg lucideFlame class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ r.stats!.currentStreak }}{{ i18n.t('-day streak') }}
                </span>
              }
            </div>
            @if (r.nextLevel) {
              <hlm-progress class="level-bar" [value]="progressPct()" [attr.aria-label]="i18n.t('Progress to') + ' ' + r.nextLevel"><hlm-progress-indicator /></hlm-progress>
              <p class="level-hint">{{ (r.nextLevelPoints || 0) - r.points }} {{ i18n.t('points to') }} <strong>{{ r.nextLevel }}</strong></p>
            } @else {
              <p class="level-hint">{{ i18n.t("You've reached the top level — thank you for your service. 🎉") }}</p>
            }
          </section>

          <!-- Lifetime stats -->
          <div class="tiles" role="list" [attr.aria-label]="i18n.t('Your civic impact')">
            <ui-stat-tile role="listitem" wrap [value]="r.stats?.reportsFiled || 0" [label]="i18n.t('Reports filed')" tone="brand" />
            <ui-stat-tile role="listitem" wrap [value]="r.stats?.reportsVerified || 0" [label]="i18n.t('Verified')" tone="verified" />
            <ui-stat-tile role="listitem" wrap [value]="r.stats?.reportsResolved || 0" [label]="i18n.t('Resolved')" tone="resolved" />
            <ui-stat-tile role="listitem" wrap [value]="r.stats?.votesCast || 0" [label]="i18n.t('Votes cast')" />
            <ui-stat-tile role="listitem" wrap [value]="r.stats?.updatesPosted || 0" [label]="i18n.t('Updates posted')" />
            <ui-stat-tile role="listitem" wrap [value]="r.stats?.longestStreak || 0" [label]="i18n.t('Best streak')" />
          </div>

          <!-- Badges (earned + locked) -->
          @if (r.allBadges?.length) {
            <section class="block" aria-labelledby="ct-badges">
              <h2 id="ct-badges" class="block-title">{{ i18n.t('Badges') }}</h2>
              <ul class="badges">
                @for (b of r.allBadges!; track b.slug) {
                  <li hlmCard class="badge-card" [class.is-locked]="!b.earned" [title]="b.criteria">
                    <span class="badge-ico">
                      @if (b.earned) { <svg lucideAward aria-hidden="true"></svg> } @else { <svg lucideLock aria-hidden="true"></svg> }
                    </span>
                    <span class="badge-label">{{ b.label }}</span>
                    <span hlmBadge [variant]="b.earned ? 'resolved' : 'secondary'">{{ b.earned ? i18n.t('Earned') : i18n.t('Locked') }}</span>
                    @if (!b.earned) { <span class="badge-crit">{{ b.criteria }}</span> }
                  </li>
                }
              </ul>
            </section>
          }

          <!-- Recent reports -->
          <section class="block" aria-labelledby="ct-recent">
            <div class="block-head">
              <h2 id="ct-recent" class="block-title">{{ i18n.t('Your recent reports') }}</h2>
              <a hlmBtn variant="link" size="sm" routerLink="/issues" [queryParams]="{ mine: true }">{{ i18n.t('View all') }}</a>
            </div>
            @if (myReports().length) {
              <ul class="rows">
                @for (it of myReports(); track it.id) {
                  <li>
                    <ui-list-card dense asideCompact [title]="it.title" [link]="['/issues', it.id]">
                      <div aside><app-issue-status-badge [status]="it.displayStatus" /></div>
                    </ui-list-card>
                  </li>
                }
              </ul>
            } @else {
              <ui-async state="empty" [emptyText]="i18n.t('No reports yet.')">
                <a emptyActions hlmBtn size="sm" routerLink="/report">{{ i18n.t('Report an issue') }}</a>
              </ui-async>
            }
          </section>

          <!-- Issues the citizen follows — votes auto-follow, so this is the
               personal watchlist the notification stream draws from. -->
          <section class="block" aria-labelledby="ct-follow">
            <div class="block-head">
              <h2 id="ct-follow" class="block-title">{{ i18n.t('Issues you follow') }}</h2>
              @if (followed().length) { <span hlmBadge variant="secondary">{{ followed().length }}</span> }
            </div>
            @if (followed().length) {
              <ul class="rows">
                @for (it of followView().items; track it.id) {
                  <li>
                    <ui-list-card dense asideCompact [title]="it.title" [link]="['/issues', it.id]">
                      <div aside><app-issue-status-badge [status]="it.displayStatus" /></div>
                    </ui-list-card>
                  </li>
                }
              </ul>
              @if (followView().pageCount > 1 || followList.pageSize() !== followSizes[0]) {
                <ui-pager class="pager" [page]="followView().page" [hasMore]="followView().page < followView().pageCount"
                  [lastPage]="followView().pageCount" [pageSize]="followList.pageSize()" [pageSizes]="followSizes"
                  [sizeLabel]="i18n.t('Issues per page')"
                  (first)="followList.go(1)" (prev)="followList.go(followView().page - 1)" (next)="followList.go(followView().page + 1)"
                  (last)="followList.go(followView().pageCount)" (pageSizeChange)="followList.setPageSize($event)" />
              }
            } @else {
              <ui-async state="empty" [emptyText]="i18n.t('Nothing followed yet — confirming an issue or tapping Follow subscribes you to its updates.')" />
            }
          </section>

          <!-- Leaderboard opt-in + Top Contributors -->
          <section class="block" aria-labelledby="ct-top">
            <h2 id="ct-top" class="block-title">{{ i18n.t('Top contributors') }}</h2>
            <label class="optin-row">
              <hlm-checkbox [checked]="r.leaderboardOptIn" (checkedChange)="toggleOptIn($event)" [disabled]="savingOptIn()" />
              <span>
                <strong>{{ i18n.t('Show me on the public leaderboard') }}</strong>
                <span class="optin-hint">{{ i18n.t('Your display name and points become visible to everyone. You can turn this off anytime.') }}</span>
              </span>
            </label>

            @if (leaderboard().length) {
              <ui-data-table [columns]="boardColumns()" [rows]="leaderboard()" [rowKey]="rankKey" [paginate]="false"
                [caption]="i18n.t('Top contributors')">
                <ng-template uiCell="points" let-row>{{ row.points | number }} {{ i18n.t('pts') }}</ng-template>
              </ui-data-table>
            } @else {
              <ui-async state="empty" [emptyText]="i18n.t('No one has opted in yet. Be the first — tick the box above.')" />
            }
          </section>
        }
      </ui-async>
    </ui-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .page-head { padding: 0 0 var(--ds-space-md); }
    /* Unlayered: beats the helm card recipe. */
    .level-card { gap: var(--ds-space-sm); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); border-color: var(--border-brand); box-shadow: var(--ds-shadow-xs); }
    .level-top { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .level-text { display: flex; align-items: center; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .level-name { font-size: var(--ds-text-section-title); font-weight: 700; line-height: var(--ds-text-section-title-leading); color: var(--text-primary); }
    .level-bar { height: 0.5rem; }
    .level-hint { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .level-hint strong { color: var(--text-primary); }

    .tiles { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fit, minmax(min(8rem, 100%), 1fr)); margin-top: var(--ds-space-md); }
    @media (max-width: 30rem) { .tiles { grid-template-columns: 1fr 1fr; } }

    .block { display: flex; flex-direction: column; gap: var(--ds-space-sm); margin-top: var(--ds-space-lg); }
    .block-head { display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-xs); }
    .block-title {
      margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
      line-height: var(--ds-text-section-title-leading); color: var(--text-primary);
    }

    .badges { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fill, minmax(min(9rem, 100%), 1fr)); }
    .badge-card { align-items: center; text-align: center; gap: var(--ds-space-2xs); padding: var(--ds-space-sm); border-radius: var(--ds-radius-md); box-shadow: none; }
    .badge-card.is-locked { background: var(--surface-muted); }
    .badge-ico { display: grid; place-items: center; width: 2rem; height: 2rem; border-radius: var(--ds-radius-pill); background: var(--status-pending-bg); color: var(--status-pending-fg); }
    .is-locked .badge-ico { background: var(--surface-card); color: var(--text-muted); }
    .badge-ico svg { width: 1rem; height: 1rem; }
    .badge-label { font-size: var(--ds-text-label); font-weight: 650; line-height: var(--ds-text-label-leading); color: var(--text-primary); }
    .badge-crit { font-size: var(--ds-text-micro); color: var(--text-muted); }

    .rows { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .pager { margin-top: var(--ds-space-xs); }

    .optin-row {
      display: flex; align-items: flex-start; gap: var(--ds-space-xs); padding: var(--ds-space-sm) var(--ds-space-md); cursor: pointer;
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-muted);
    }
    .optin-row strong { display: block; font-size: var(--ds-text-label); color: var(--text-primary); }
    .optin-hint { display: block; margin-top: 0.1rem; font-size: var(--ds-text-meta); color: var(--text-secondary); }
  `],
})
export class ContributionsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  /** Inside /profile's Contributions tab: the profile page owns the <h1>. */
  readonly embedded = input(false, { transform: booleanAttribute });
  private readonly reputation = inject(ReputationService);
  private readonly issues = inject(IssueService);
  private readonly toast = inject(ToastService);

  readonly followSizes = FOLLOW_SIZES;
  readonly followList = urlListState({}, { pageSize: FOLLOW_SIZES[0], pageSizes: FOLLOW_SIZES });
  readonly followView = computed(() => pageSlice(this.followed(), this.followList.page(), this.followList.pageSize()));
  readonly rankKey = (row: ContributorRow) => row.rank;

  readonly repState = computed<AsyncState>(() => {
    if (this.rep()) return 'ready';
    if (this.loading()) return 'loading';
    return 'error';
  });

  readonly boardColumns = computed<DataTableColumn<ContributorRow>[]>(() => [
    { key: 'rank', header: '#', align: 'end' },
    { key: 'displayName', header: this.i18n.t('Name') },
    { key: 'level', header: this.i18n.t('Level') },
    { key: 'points', header: this.i18n.t('Points'), align: 'end' },
  ]);

  readonly rep = signal<Reputation | null>(null);
  readonly loading = signal(true);
  readonly savingOptIn = signal(false);
  readonly myReports = signal<Issue[]>([]);
  readonly followed = signal<Issue[]>([]);
  readonly leaderboard = signal<ContributorRow[]>([]);

  readonly progressPct = computed(() => {
    const r = this.rep();
    if (!r || !r.nextLevelPoints) return 100;
    return Math.min(100, Math.round((r.points / r.nextLevelPoints) * 100));
  });

  ngOnInit(): void {
    this.loadRep();
    this.issues.list({ mine: true, limit: 5 }).subscribe({ next: (l) => this.myReports.set(l), error: () => {} });
    this.issues.following().subscribe({ next: (l) => this.followed.set(l), error: () => {} });
    this.reputation.contributorLeaderboard(20).subscribe({ next: (l) => this.leaderboard.set(l), error: () => {} });
  }

  loadRep(): void {
    this.loading.set(true);
    this.reputation.loadMine(true).subscribe({
      next: (r) => {
        this.rep.set(r);
        this.loading.set(false);
      },
      error: () => this.loading.set(false)
    });
  }

  toggleOptIn(optIn: boolean): void {
    this.savingOptIn.set(true);
    this.reputation.setLeaderboardOptIn(optIn).subscribe({
      next: () => {
        const cur = this.rep();
        if (cur) this.rep.set({ ...cur, leaderboardOptIn: optIn });
        this.savingOptIn.set(false);
        // Refresh the board so the user sees themselves appear/disappear.
        this.reputation.contributorLeaderboard(20).subscribe({ next: (l) => this.leaderboard.set(l), error: () => {} });
      },
      error: () => {
        this.savingOptIn.set(false);
        this.toast.error(this.i18n.t('Could not update your leaderboard setting.'));
      }
    });
  }
}
