import { Component, ChangeDetectionStrategy } from '@angular/core';
import { LucideBuilding2, LucideShield, LucideTrophy, LucideUsers, provideLucideIcons } from '@lucide/angular';
import { HubShellComponent, HubTab } from '../../shared/hub-shell/hub-shell.component';

/**
 * Government hub — the single destination for everything about Tamil Nadu's
 * government, consolidated into one tab bar: WHO governs (Departments · Ministers · Police)
 * and the separate Accountability view. Commitments and delivery evidence have
 * one public home at /announcements instead of being repeated in this hub.
 */
@Component({
  selector: 'app-government-hub',
  standalone: true,
  imports: [HubShellComponent],
  providers: [provideLucideIcons(LucideBuilding2, LucideUsers, LucideShield, LucideTrophy)],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-hub-shell
      eyebrow="Government of Tamil Nadu"
      eyebrowTa="தமிழ்நாடு அரசு"
      title="Who governs — and how they're doing"
      sub="Explore departments, Ministers and the police directory, then follow independent public records built from citizen reports."
      [tabs]="tabs"
    />
  `
})
export class GovernmentHubComponent {
  readonly tabs: HubTab[] = [
    { link: '/government/departments', label: 'Departments', icon: 'building-2', group: 'who' },
    { link: '/government/ministers', label: 'Ministers', icon: 'users', group: 'who' },
    { link: '/government/police', label: 'Police', icon: 'shield', group: 'who' },
    { link: '/assemblies', label: 'Assembly records', icon: 'trophy', group: 'perf' }
  ];
}
