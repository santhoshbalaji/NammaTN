import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmAccordionImports } from '@spartan-ng/helm/accordion';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { PoliceHierarchy, PoliceHierarchyDivision, PoliceHierarchyPost, PoliceHierarchyStation } from '../../core/police/police.models';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { DisplayCasePipe, displayCase } from '../../ui/display-text';
import { PanelComponent } from '../../ui/panel.component';
import { injectPoliceStructureI18n } from './police-structure.i18n';

/**
 * The full chain of posts of one police office, as its official Contact Us
 * page lists it: the head and command posts by rank, then each sub-division
 * with its officer in charge and its police stations. A post shows whether or
 * not anyone holds it: its officer's name, "Vacant" when the page says so, or
 * "Not named" when the page leaves the name blank.
 *
 *   <app-police-hierarchy [data]="n.hierarchy" />
 */
@Component({
  selector: 'app-police-hierarchy',
  imports: [
    RouterLink, HlmAccordionImports, HlmBadge, DisplayCasePipe, DataTableComponent, DataTableCellDirective,
    PanelComponent, SourceNoteComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @let h = data();
    <ui-panel [level]="2" [title]="i18n.t('Full structure of posts')" [description]="summary()">
      <section class="ph-block">
        @if (h.divisions.length) { <h3 class="ph-h">{{ i18n.t('Command posts') }}</h3> }
        <ui-data-table [columns]="postColumns()" [rows]="commandPosts()" [rowKey]="postKey" [caption]="i18n.t('Command posts')" [paginate]="false">
          <ng-template uiCell="post" let-row>
            <span class="ph-cell">{{ postLabel(row) }}@if (row.place) { <span class="ph-place">{{ row.place | displayCase }}</span> }</span>
          </ng-template>
          <ng-template uiCell="name" let-row>
            @if (row.name) { <span class="ph-cell">{{ row.name | displayCase }}</span> }
            @else if (row.vacant) { <span hlmBadge variant="pending">{{ i18n.t('Vacant') }}</span> }
            @else { <span class="ph-muted">{{ i18n.t('Not named') }}</span> }
          </ng-template>
        </ui-data-table>
      </section>

      @for (g of groups(); track g.title) {
        <section class="ph-block">
          <h3 class="ph-h">{{ i18n.t(g.title) }} · {{ g.divisions.length }}</h3>
          <hlm-accordion type="multiple">
            @for (d of g.divisions; track d.name) {
              <hlm-accordion-item>
                <hlm-accordion-trigger>
                  <span class="ph-row">
                    <span class="ph-name">{{ d.name | displayCase }}</span>
                    <span class="ph-meta">
                      @for (o of d.officers; track $index) {
                        <span>{{ o.rankAbbr }} · @if (o.name) { {{ o.name | displayCase }} } @else { {{ i18n.t(o.vacant ? 'Vacant' : 'Not named') }} }</span>
                      } @empty { <span>{{ i18n.t('No officer in charge listed') }}</span> }
                      @if (d.stations.length) { <span>{{ d.stations.length }} {{ i18n.t(d.stations.length === 1 ? 'station' : 'stations') }}</span> }
                    </span>
                  </span>
                </hlm-accordion-trigger>
                <hlm-accordion-content>
                  @if (d.stations.length) {
                    <ui-data-table [columns]="stationColumns()" [rows]="d.stations" [rowKey]="stationKey" [caption]="d.name" [paginate]="false">
                      <ng-template uiCell="name" let-row>
                        @if (row.stationId) { <a class="ph-cell" [routerLink]="['/police/stations', row.stationId]">{{ row.name | displayCase }}</a> }
                        @else { <span class="ph-cell">{{ row.name | displayCase }}</span> }
                      </ng-template>
                      <ng-template uiCell="officer" let-row>
                        @if (row.officer) { <span class="ph-cell">{{ row.officer | displayCase }}</span> }
                        @else if (row.vacant) { <span hlmBadge variant="pending">{{ i18n.t('Vacant') }}</span> }
                        @else { <span class="ph-muted">{{ i18n.t('Not named') }}</span> }
                      </ng-template>
                    </ui-data-table>
                  } @else {
                    <p>{{ i18n.t('The official page lists no police station under this post.') }}</p>
                  }
                </hlm-accordion-content>
              </hlm-accordion-item>
            }
          </hlm-accordion>
        </section>
      }

      <ui-source-note foot compact [asOf]="h.asOf" [asOfLabel]="i18n.t('Read on')"
        [sources]="[{ label: 'police.tn.gov.in', href: 'https://www.police.tn.gov.in/citizenportal/contact-us/dist' }]"
        [coverage]="i18n.t('Posts, vacancies and sub-divisions as the official contact page lists them. “Not named” means the page leaves the name blank.')" />
    </ui-panel>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .ph-block + .ph-block { margin-top: var(--ds-space-md); }
    .ph-h { margin: 0 0 var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 700; color: var(--text-primary); }
    .ph-row { display: flex; flex-direction: column; gap: 0.15rem; min-width: 0; text-align: start; }
    .ph-name { font-weight: 650; color: var(--text-primary); overflow-wrap: anywhere; }
    .ph-meta { display: flex; flex-wrap: wrap; gap: 0.1rem var(--ds-space-sm); font-size: var(--ds-text-meta); font-weight: 400; color: var(--text-secondary); }
    /* Table cells do not wrap by default; these must, so the officer stays in view on a phone. */
    .ph-cell { white-space: normal; overflow-wrap: anywhere; }
    .ph-place { display: block; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ph-muted { color: var(--text-muted); }
  `],
})
export class PoliceHierarchyComponent {
  protected readonly i18n = injectPoliceStructureI18n();
  readonly data = input.required<PoliceHierarchy>();

  /** Every post above the sub-divisions, most senior first (page order). */
  protected readonly commandPosts = computed<PoliceHierarchyPost[]>(() => this.data().levels.flatMap((l) => l.posts));

  protected readonly groups = computed<{ title: string; divisions: PoliceHierarchyDivision[] }[]>(() => {
    const all = this.data().divisions;
    // Tiruppur City lists its stations under each Deputy Commissioner's half, not under a sub-division.
    const half = (d: PoliceHierarchyDivision) => !d.special && d.officers[0]?.rankAbbr === 'DCP';
    return [
      { title: 'Sub-divisions', divisions: all.filter((d) => !d.special && !half(d)) },
      { title: 'Stations by Deputy Commissioner', divisions: all.filter(half) },
      { title: 'Special wings', divisions: all.filter((d) => d.special) },
    ].filter((g) => g.divisions.length);
  });

  protected readonly summary = computed(() => {
    const h = this.data();
    const parts = [`${h.postCount} ${this.i18n.t('posts listed')}`];
    if (h.vacantCount) parts.push(`${h.vacantCount} ${this.i18n.t('vacant')}`);
    if (h.stationCount) parts.push(`${h.stationCount} ${this.i18n.t('police stations')}`);
    return parts.join(' · ');
  });

  protected readonly postColumns = computed<DataTableColumn<PoliceHierarchyPost>[]>(() => [
    { key: 'post', header: this.i18n.t('Post') },
    { key: 'name', header: this.i18n.t('Officer') },
  ]);
  protected readonly stationColumns = computed<DataTableColumn<PoliceHierarchyStation>[]>(() => [
    { key: 'name', header: this.i18n.t('Police station') },
    { key: 'officer', header: this.i18n.t('Officer in charge') },
  ]);
  protected readonly postKey = (p: PoliceHierarchyPost) => `${p.post}|${p.place ?? ''}|${this.commandPosts().indexOf(p)}`;
  protected readonly stationKey = (s: PoliceHierarchyStation) => s.name;

  /** "ADDITIONAL SUPERINTENDENT OF POLICE" in the reader's language; a special unit's own wording stays as published. */
  protected postLabel(p: PoliceHierarchyPost): string {
    return p.post === p.post.toUpperCase() && p.post.includes(' OF POLICE') ? this.i18n.t(displayCase(p.post)) : p.post;
  }
}
