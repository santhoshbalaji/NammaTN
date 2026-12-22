import { HttpClient } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { environment } from '../../../environments/environment';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { AdminNavComponent } from './admin-nav.component';
import { injectAdminI18n } from './admin.i18n';

export interface VisitWeek {
  weekStart: string;
  visitors: number;
  visits: number;
  new: number;
  returnedWithinWeek: number;
  returnedWithinMonth: number;
  returnedLater: number;
}

const returned = (w: VisitWeek): number => w.returnedWithinWeek + w.returnedWithinMonth + w.returnedLater;

/** Share of answering devices that had been here before; null before any answered. */
export function returningShare(w: VisitWeek): number | null {
  const all = w.new + returned(w);
  return all ? Math.round((returned(w) / all) * 100) : null;
}

/** Visitors (`/admin/visits`): weekly totals and how many devices came back. */
@Component({
  selector: 'app-admin-visits',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DashboardPageComponent, PageHeaderComponent, AdminNavComponent, AsyncComponent, DataTableComponent, NoticeComponent],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [bordered]="false" [title]="i18n.t('Visitors')"
        [description]="i18n.t('Website visitors by week, and how many had been here before. Only totals are kept, never who visited.')" />
      <app-admin-nav active="visits" />
      <ui-async [state]="state()" [skeletonRows]="6" [errorText]="i18n.t('Could not load the visitor counts.')"
        [emptyText]="i18n.t('No visits counted yet.')" (retry)="load()">
        <ui-notice tone="muted">{{ i18n.t('Before 23 December 2026 visitors were undercounted, and returning visitors were not counted at all. The Android and iPhone apps are not included.') }}</ui-notice>
        <ui-data-table [columns]="columns()" [rows]="weeks()" [pageSize]="10" [pageSizes]="[10, 25]" [caption]="i18n.t('Visitors by week')" />
      </ui-async>
    </ui-dashboard-page>
  `,
})
export class AdminVisitsComponent {
  readonly i18n = injectAdminI18n();
  private readonly http = inject(HttpClient);

  readonly weeks = signal<VisitWeek[]>([]);
  readonly state = signal<AsyncState>('loading');
  readonly columns = computed<DataTableColumn<VisitWeek>[]>(() => [
    { key: 'weekStart', header: this.i18n.t('Week from'), sortable: true },
    { key: 'visitors', header: this.i18n.t('Daily visitors, added up'), align: 'end', sortable: true },
    { key: 'visits', header: this.i18n.t('Visits'), align: 'end', sortable: true },
    { key: 'new', header: this.i18n.t('First visit'), align: 'end', value: (w) => (returningShare(w) === null ? null : w.new) },
    { key: 'returned', header: this.i18n.t('Came back'), align: 'end', value: (w) => (returningShare(w) === null ? null : returned(w)) },
    { key: 'share', header: this.i18n.t('Share who came back'), align: 'end', value: (w) => { const s = returningShare(w); return s === null ? null : `${s}%`; } },
  ]);

  constructor() {
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.http.get<VisitWeek[]>(`${environment.apiUrl}/admin/visits`).subscribe({
      next: (weeks) => {
        this.weeks.set(weeks);
        this.state.set(weeks.length ? 'ready' : 'empty');
      },
      error: () => this.state.set('error'),
    });
  }
}
