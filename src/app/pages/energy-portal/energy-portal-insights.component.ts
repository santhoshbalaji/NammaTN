import { ChangeDetectionStrategy, Component } from '@angular/core';
import { inject } from '@angular/core';
import { PortalInsightsComponent } from '../../shared/portal-insights/portal-insights.component';
import { OfficialService } from '../../core/official/official.service';

/** Thin wrapper — mounts the shared `<app-portal-insights>` against the energy
 *  official's own scoped `insights()` endpoint (SLA, trends, aging, breakdowns). */
@Component({
  selector: 'app-energy-portal-insights',
  standalone: true,
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [PortalInsightsComponent],
  template: `
    <app-portal-insights [fetch]="fetch" heading="Energy insights" queueLink="/energy-portal/issues" />
  `,
})
export class EnergyPortalInsightsComponent {
  private readonly official = inject(OfficialService);
  readonly fetch = () => this.official.insights();
}
