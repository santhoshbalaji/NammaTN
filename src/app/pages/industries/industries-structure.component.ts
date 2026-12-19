import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { LucideArrowUpRight } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { IndustryStructure, IndustryStructureAgency, IndustryStructureDepartment } from '../../core/industries/industries.models';
import { IndustriesService } from '../../core/industries/industries.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { PanelComponent } from '../../ui/panel.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { TreeComponent, TreeRowDirective, type UiTreeNode } from '../../ui/tree.component';
import { INDUSTRIES_DISTRICT_TA, INDUSTRY_SERVICES } from './industries-district.data';

type Row =
  | { type: 'department'; dept: IndustryStructureDepartment }
  | { type: 'agency'; agency: IndustryStructureAgency; dept: IndustryStructureDepartment }
  | { type: 'unit'; name: string; count: number; pages: string; dept: IndustryStructureDepartment };

const KIND_LABEL: Record<string, string> = {
  agency: 'Agency',
  corporation: 'Corporation',
  undertaking: 'Public sector undertaking',
  directorate: 'Commissionerate',
  institute: 'Institute',
  mission: 'Mission',
};

/**
 * The Structure tab of /industries (`?view=structure`): the two Secretariat
 * departments that run industry policy — IIP&C and MSME — and the bodies under
 * each, as a `ui-tree` (department → agency → published sub-units), the same
 * pattern as /police/structure. Every row cites its Policy Note pages; no
 * officer names (the notes do not name agency heads).
 */
@Component({
  selector: 'app-industries-structure',
  imports: [HlmBadge, AsyncComponent, ListCardComponent, PanelComponent, SourceNoteComponent, StatTileComponent, TreeComponent, TreeRowDirective, LucideArrowUpRight],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="is-view">
      <ui-panel [level]="2" [title]="i18n.t('What do you want to do?')" [description]="i18n.t('Official places to start. Each opens the agency’s own site.')">
        <ul class="is-services">
          @for (svc of services; track svc.key) {
            <li>
              <ui-list-card dense [level]="3" [title]="pick(svc.title, svc.titleTa)" [description]="pick(svc.body, svc.bodyTa)">
                <p class="is-meta"><a class="is-link" [href]="svc.href" target="_blank" rel="noopener">{{ pick(svc.agency, svc.agencyTa) }} <svg lucideArrowUpRight aria-hidden="true"></svg></a></p>
              </ui-list-card>
            </li>
          }
        </ul>
      </ui-panel>

      <p class="db-lead"><strong>{{ i18n.t('Who runs industry policy in Tamil Nadu') }}</strong> —
        {{ i18n.t('Two Secretariat departments share it: Industries, Investment Promotion and Commerce (large investments, industrial parks, State industrial companies) and MSME (small enterprises, entrepreneurship, startups). Each body below is listed as published in its department’s Policy Note 2026-27.') }}</p>

      <ui-async [state]="state()" [skeletonRows]="5" [errorText]="i18n.t('Could not load the department structure.')" (retry)="load()">
        @if (data(); as d) {
          <div class="db-kpis" role="list" [attr.aria-label]="i18n.t('Industry departments in numbers')">
            <ui-stat-tile role="listitem" wrap [value]="d.departments.length" [label]="i18n.t('Departments')" />
            @for (dept of d.departments; track dept.slug) {
              <ui-stat-tile role="listitem" wrap [value]="dept.agencies.length" [label]="i18n.tf('Bodies under {dept}', { dept: dept.abbr || dept.name })" />
            }
            <ui-stat-tile role="listitem" wrap [value]="dicCount()" [label]="i18n.t('District Industries Centres')" />
          </div>

          @for (dept of d.departments; track dept.slug) {
            <ui-panel [level]="2" [title]="dept.name" [count]="dept.agencies.length" [description]="dept.function">
              @if (dept.abbr) { <span actions hlmBadge variant="secondary">{{ dept.abbr }}</span> }
              <ui-tree [nodes]="trees().get(dept.slug) ?? []" [expanded]="[dept.slug]" [ariaLabel]="dept.name">
                <ng-template uiTreeRow let-row>
                  @switch (row.type) {
                    @case ('department') {
                      <div class="is-row">
                        <div class="is-row-main"><strong class="is-name">{{ row.dept.name }}</strong>
                          <span hlmBadge variant="outline">{{ i18n.t('Secretariat department') }}</span></div>
                        <p class="is-meta">
                          @if (row.dept.url) { <a class="is-link" [href]="row.dept.url" target="_blank" rel="noopener">{{ i18n.t('Official site') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a> }
                          <a class="is-link" [href]="row.dept.sourceUrl" target="_blank" rel="noopener">{{ i18n.t('Policy Note 2026-27') }}, {{ i18n.t('PDF p.') }} {{ row.dept.sourcePage }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
                        </p>
                      </div>
                    }
                    @case ('agency') {
                      <div class="is-row">
                        <div class="is-row-main">
                          <strong class="is-name">{{ row.agency.name }}</strong>
                          @if (row.agency.abbr && row.agency.abbr !== row.agency.name) { <span hlmBadge variant="outline">{{ row.agency.abbr }}</span> }
                          <span hlmBadge variant="secondary">{{ i18n.t(kindLabel(row.agency.kind)) }}</span>
                        </div>
                        <p class="is-fn">{{ row.agency.function }}</p>
                        <p class="is-meta">
                          @if (row.agency.url) {
                            <a class="is-link" [href]="row.agency.url" target="_blank" rel="noopener">{{ i18n.t('Official site') }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
                          } @else { <span>{{ i18n.t('Official site not listed') }}</span> }
                          <a class="is-link" [href]="row.dept.sourceUrl" target="_blank" rel="noopener">{{ i18n.t('PDF pp.') }} {{ row.agency.pages }} <svg lucideArrowUpRight aria-hidden="true"></svg></a>
                        </p>
                      </div>
                    }
                    @case ('unit') {
                      <div class="is-row">
                        <div class="is-row-main"><strong class="is-name">{{ i18n.t(row.name) }}</strong>
                          <span hlmBadge variant="outline">{{ row.count }}</span></div>
                        <p class="is-meta"><span>{{ i18n.t('One in every district') }}</span><span>{{ i18n.t('PDF p.') }} {{ row.pages }}</span></p>
                      </div>
                    }
                  }
                </ng-template>
              </ui-tree>
              <ui-source-note foot compact [sources]="[{ label: dept.sourceTitle, href: dept.sourceUrl }]"
                [coverage]="d.pageConvention + ' ' + i18n.t('Heads of these bodies are not named in the notes, so no officer names are shown.')" />
            </ui-panel>
          }
        }
      </ui-async>
    </div>
  `,
  styles: [`
    :host { display: block; }
    .is-services { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(2, minmax(0, 1fr)); }
    @media (max-width: 48rem) { .is-services { grid-template-columns: minmax(0, 1fr); } }
    .is-view { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .is-row { display: flex; flex-direction: column; gap: 0.2rem; min-width: 0; padding: 0.55rem 0 0.35rem; }
    .is-row-main { display: flex; flex-wrap: wrap; align-items: center; gap: 0.25rem var(--ds-space-xs); min-width: 0; }
    .is-name { font-weight: 650; color: var(--text-primary); overflow-wrap: anywhere; }
    .is-fn { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); max-width: 70ch; }
    .is-meta { display: flex; flex-wrap: wrap; gap: 0.25rem var(--ds-space-sm); margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .is-link { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .is-link:hover { text-decoration: underline; }
    .is-link:focus-visible { outline: none; border-radius: var(--ds-radius-sm); box-shadow: var(--focus-ring); }
    .is-link svg { width: 0.85rem; height: 0.85rem; }
  `],
})
export class IndustriesStructureComponent implements OnInit {
  readonly i18n = injectDashboardI18n();
  private readonly industries = inject(IndustriesService);
  readonly services = INDUSTRY_SERVICES;

  constructor() {
    this.i18n.extend(INDUSTRIES_DISTRICT_TA);
  }

  pick(en: string, ta: string): string {
    return this.i18n.lang() === 'ta' ? ta : en;
  }
  private readonly destroyRef = inject(DestroyRef);

  readonly data = signal<IndustryStructure | null>(null);
  readonly failed = signal(false);

  readonly state = computed<AsyncState>(() => (this.failed() ? 'error' : this.data() ? 'ready' : 'loading'));

  readonly dicCount = computed(() => {
    for (const d of this.data()?.departments ?? []) {
      for (const a of d.agencies) {
        const dic = a.units?.find((u) => u.name === 'District Industries Centres');
        if (dic) return dic.count;
      }
    }
    return 0;
  });

  /** One tree per department, built once per payload (stable node identity for ui-tree). */
  readonly trees = computed(() => new Map((this.data()?.departments ?? []).map((d) => [d.slug, this.treeFor(d)] as const)));

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.failed.set(false);
    const sub = this.industries.structure().subscribe({
      next: (s) => this.data.set(s),
      error: () => this.failed.set(true),
    });
    this.destroyRef.onDestroy(() => sub.unsubscribe());
  }

  kindLabel(kind: string): string {
    return KIND_LABEL[kind] ?? kind;
  }

  treeFor(dept: IndustryStructureDepartment): UiTreeNode<Row>[] {
    return [{
      id: dept.slug,
      label: dept.name,
      data: { type: 'department', dept },
      children: dept.agencies.map((agency) => ({
        id: `${dept.slug}-${agency.slug}`,
        label: agency.name,
        data: { type: 'agency', agency, dept } as Row,
        children: (agency.units ?? []).map((u) => ({
          id: `${dept.slug}-${agency.slug}-${u.name}`,
          label: u.name,
          data: { type: 'unit', name: u.name, count: u.count, pages: u.pages, dept } as Row,
        })),
      })),
    }];
  }
}
