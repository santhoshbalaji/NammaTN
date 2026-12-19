import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { PortalInsightsComponent } from '../../shared/portal-insights/portal-insights.component';
import { BarListComponent, BarListRow } from '../../shared/charts/bar-list.component';
import { OfficialService } from '../../core/official/official.service';
import { PortalAssetsService } from '../../core/portal/portal-assets.service';
import { I18nService } from '../../core/i18n/i18n.service';
import { PanelComponent } from '../../ui/panel.component';

/** Thin wrapper — mounts the shared `<app-portal-insights>` against the
 *  department official's own scoped `insights()` endpoint. For highways
 *  officials it projects an extra "Open issues by road class" card into the
 *  shared view's extension slot (Phase 3). */
@Component({
  selector: 'app-department-portal-insights',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalInsightsComponent, BarListComponent, PanelComponent],
  template: `
    <app-portal-insights [fetch]="fetch" heading="Department insights" queueLink="/department-portal/issues">
      @if (roadClassRows().length) {
        <ui-panel [title]="i18n.t('Open issues by road class')">
          <app-bar-list [rows]="roadClassRows()" colorVar="--status-pending-fg" />
        </ui-panel>
      }
    </app-portal-insights>
  `,
})
export class DepartmentPortalInsightsComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly assetsApi = inject(PortalAssetsService);

  readonly fetch = () => this.official.insights();

  private readonly roadClasses = signal<{ class: string; open: number }[]>([]);

  readonly roadClassRows = computed<BarListRow[]>(() =>
    [...this.roadClasses()]
      .sort((a, b) => b.open - a.open)
      .map((r) => ({ label: r.class, count: r.open }))
  );

  ngOnInit(): void {
    // Highways-only slice — resolves the official's own department first, then
    // pulls the public road-class scorecard split. Degrades silently for
    // everyone else (the card simply never renders).
    this.official.myAssignments().subscribe({
      next: (r) => {
        if (!(r.assignments ?? []).some((a) => a.departmentSlug === 'highways')) return;
        this.assetsApi.scorecard('highways').subscribe({
          next: (sc) => this.roadClasses.set((sc.byRoadClass ?? []).map((c) => ({ class: c.class, open: c.open }))),
          error: () => {}
        });
      },
      error: () => {}
    });
  }
}
