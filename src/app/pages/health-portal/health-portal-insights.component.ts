import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { PortalInsightsComponent } from '../../shared/portal-insights/portal-insights.component';
import { PortalService } from '../../core/portal/portal.service';

/** Thin wrapper — mounts the shared `<app-portal-insights>` against the
 *  generic `/portal/insights` endpoint, scoped server-side to the caller's
 *  Health Portal tier (ministry/district/hospital). */
@Component({
  selector: 'app-health-portal-insights',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalInsightsComponent],
  template: `<app-portal-insights [fetch]="fetch" heading="Health insights" queueLink="/health-portal/issues" />`
})
export class HealthPortalInsightsComponent {
  private readonly portal = inject(PortalService);

  readonly fetch = () => this.portal.insights();
}
