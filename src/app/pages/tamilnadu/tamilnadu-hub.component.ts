import { Component, ChangeDetectionStrategy } from '@angular/core';
import { LucideMap, LucideMapPin, provideLucideIcons } from '@lucide/angular';
import { HubShellComponent, HubTab } from '../../shared/hub-shell/hub-shell.component';

/**
 * Tamil Nadu hub — the geography pillar's single door. It unifies the
 * "know your state" views (Districts · Local map) under one shared tab bar,
 * mirroring the Government hub. A citizen can move between the district
 * profiles and the revenue/offices map without losing context — so all of
 * this geography reference data lives behind ONE sidebar entry instead of
 * several flat ones.
 */
@Component({
  selector: 'app-tamilnadu-hub',
  standalone: true,
  imports: [HubShellComponent],
  providers: [provideLucideIcons(LucideMapPin, LucideMap)],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <app-hub-shell
      eyebrow="Tamil Nadu"
      eyebrowTa="தமிழ்நாடு"
      title="Know your Tamil Nadu"
      sub="All 38 districts, the revenue map, and the offices and officials that govern your area."
      [tabs]="tabs"
    />
  `
})
export class TamilNaduHubComponent {
  readonly tabs: HubTab[] = [
    { link: '/tamil-nadu/districts', label: 'Districts', icon: 'map-pin' },
    { link: '/tamil-nadu/map', label: 'Local map', icon: 'map' }
  ];
}
