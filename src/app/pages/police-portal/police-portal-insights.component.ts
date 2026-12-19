import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { PortalInsightsComponent } from '../../shared/portal-insights/portal-insights.component';
import { PortalService } from '../../core/portal/portal.service';

/** Thin wrapper — mounts the shared `<app-portal-insights>` against the
 *  generic `/portal/insights` endpoint, scoped server-side to the caller's
 *  Police Portal assignment. Additive to the existing Crime Insights tab. */
@Component({
  selector: 'app-police-portal-insights',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalInsightsComponent],
  template: `<app-portal-insights [fetch]="fetch" heading="Police insights" queueLink="/police-portal/issues" />`
})
export class PolicePortalInsightsComponent {
  private readonly portal = inject(PortalService);

  readonly fetch = () => this.portal.insights();
}
