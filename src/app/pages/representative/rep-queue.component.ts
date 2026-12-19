import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { LucideBuilding2, LucideMapPin } from '@lucide/angular';
import { I18nService } from '../../core/i18n/i18n.service';
import { RepresentativeService } from '../../core/representative/representative.service';
import { IssueService } from '../../core/issues/issue.service';
import { Issue, IssueCategory, IssuePoint, IssueSort, SORT_META } from '../../core/issues/issue.models';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { SeverityBadgeComponent } from '../../shared/issues/severity-badge.component';
import { AsyncComponent } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';

/** The representative's constituency issue queue. */
@Component({
  selector: 'app-rep-queue',
  imports: [
    FormsModule, IssuesMapComponent, IssueStatusBadgeComponent, SeverityBadgeComponent, TimeAgoPipe, AsyncComponent, ListCardComponent,
    PagerComponent, SelectDirective, LucideBuilding2, LucideMapPin,
  ],
  template: `
    <div class="queue">
      <div class="filters">
        <label class="f-field">
          <span class="sr-only">{{ i18n.t('Status') }}</span>
          <select hlmSelect [(ngModel)]="status" (ngModelChange)="reload()">
            <option value="">{{ i18n.t('All statuses') }}</option>
            <option value="unverified">{{ i18n.t('Unverified') }}</option>
            <option value="verified">{{ i18n.t('Verified') }}</option>
            <option value="fix_pending">{{ i18n.t('Fix reported') }}</option>
            <option value="resolved">{{ i18n.t('Resolved') }}</option>
            <option value="disputed">{{ i18n.t('Disputed') }}</option>
          </select>
        </label>
        <label class="f-field">
          <span class="sr-only">{{ i18n.t('Category') }}</span>
          <select hlmSelect [(ngModel)]="category" (ngModelChange)="reload()">
            <option value="">{{ i18n.t('All categories') }}</option>
            @for (c of categories(); track c.slug) { <option [value]="c.slug">{{ c.name }}</option> }
          </select>
        </label>
        <label class="f-field">
          <span class="sr-only">{{ i18n.t('Sort') }}</span>
          <select hlmSelect [(ngModel)]="sort" (ngModelChange)="reload()">
            @for (s of sortOptions; track s.key) { <option [value]="s.key">{{ i18n.t(s.label) }}</option> }
          </select>
        </label>
      </div>

      <div class="layout">
        <section class="map-col" [attr.aria-label]="i18n.t('Map')"><app-issues-map [points]="mapPoints()" [fluid]="true" (selectPoint)="open($event)" /></section>
        <section class="list-col" [attr.aria-label]="i18n.t('Issues')">
          <ui-async [state]="loading() ? 'loading' : issues().length ? 'ready' : 'empty'" skeleton="cards" [skeletonRows]="3"
            [emptyText]="i18n.t('No issues reported in your constituency yet.')">
            <ul class="cards">
              @for (i of view().items; track i.id) {
                <li>
                  <ui-list-card [title]="i.title" [description]="i.description || ''" [link]="['/issues', i.id]" [trailing]="i.createdAt | timeAgo">
                    <ng-container badges>
                      <app-issue-status-badge [status]="i.displayStatus" />
                      <app-severity-badge [severity]="i.severity" />
                    </ng-container>
                    <ng-container meta>
                      @if (i.categoryName) { <span><svg lucideBuilding2 aria-hidden="true"></svg>{{ i.categoryName }}</span> }
                      @if (i.districtName) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ i.districtName }}@if (i.acName) { · {{ i.acName }} }</span> }
                    </ng-container>
                  </ui-list-card>
                </li>
              }
            </ul>
            @if (view().pageCount > 1) {
              <ui-pager class="q-pager" [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
                (first)="page.set(1)" (prev)="page.set(view().page - 1)" (next)="page.set(view().page + 1)" (last)="page.set(view().pageCount)" />
            }
          </ui-async>
        </section>
      </div>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      .queue { display: flex; flex-direction: column; gap: var(--ds-space-md); padding-top: var(--ds-space-md); }
      .filters { display: flex; gap: var(--ds-space-xs); flex-wrap: wrap; }
      .f-field { flex: 1 1 9rem; min-width: 0; max-width: 16rem; }
      .layout { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.1fr); gap: var(--ds-space-lg); align-items: start; }
      @media (max-width: 1023px) { .layout { grid-template-columns: minmax(0, 1fr); } .map-col { order: 2; } .list-col { order: 1; } }
      .map-col { height: 30rem; border-radius: var(--ds-radius-lg); overflow: hidden; border: 1px solid var(--border-default); }
      @media (max-width: 1023px) { .map-col { height: 20rem; } }
      .cards { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-sm); }
      .q-pager { margin-top: var(--ds-space-md); }
    `
  ]
})
export class RepQueueComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly rep = inject(RepresentativeService);
  private readonly issuesApi = inject(IssueService);
  private readonly router = inject(Router);

  readonly issues = signal<Issue[]>([]);
  readonly categories = signal<IssueCategory[]>([]);
  readonly loading = signal(true);

  status = '';
  category = '';
  sort: IssueSort = 'recent';
  readonly sortOptions = (Object.entries(SORT_META) as [IssueSort, string][]).map(([key, label]) => ({ key, label }));

  /** Client-side page over the (≤100) fetched issues; back to 1 on every reload. */
  readonly page = signal(1);
  readonly view = computed(() => {
    const all = this.issues();
    const size = 20;
    const pageCount = Math.max(1, Math.ceil(all.length / size));
    const page = Math.min(Math.max(1, this.page()), pageCount);
    return { items: all.slice((page - 1) * size, page * size), page, pageCount };
  });

  readonly mapPoints = computed<IssuePoint[]>(() =>
    this.issues().filter((i) => i.mapLatitude && i.mapLongitude).map((i) => ({
      id: i.id, title: i.title, categorySlug: i.categorySlug, categoryName: i.categoryName, categoryIcon: i.categoryIcon,
      status: i.displayStatus, severity: i.severity, districtName: i.districtName, photoUrl: i.photoUrl,
      latitude: i.mapLatitude as number, longitude: i.mapLongitude as number, acId: i.acId, acName: i.acName, approximate: i.approximate
    }))
  );

  ngOnInit(): void {
    this.issuesApi.categories().subscribe({ next: (c) => this.categories.set(c), error: () => {} });
    this.reload();
  }

  reload(): void {
    this.loading.set(true);
    this.page.set(1);
    this.rep.queue({ status: this.status || undefined, category: this.category || undefined, sort: this.sort, limit: 100 }).subscribe({
      next: (items) => { this.issues.set(items); this.loading.set(false); },
      error: () => { this.issues.set([]); this.loading.set(false); }
    });
  }

  open(id: number): void {
    void this.router.navigate(['/issues', id]);
  }

}
