import { ChangeDetectionStrategy, Component, computed, effect, inject, signal } from '@angular/core';
import { DecimalPipe } from '@angular/common';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { map } from 'rxjs';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { MetaService } from '../../core/meta/meta.service';
import { policeStructureNodeMeta } from '../../core/meta/page-meta';
import type { PoliceOrgOfficer, PoliceOrgPost, PoliceStructureNode } from '../../core/police/police.models';
import { PoliceService } from '../../core/police/police.service';
import { FollowDistrictComponent, districtRef } from '../../shared/area/follow-district.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { DisplayCasePipe } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { PoliceChainComponent } from './police-chain.component';
import { PoliceHierarchyComponent } from './police-hierarchy.component';
import { injectPoliceStructureI18n, policeKindLabel } from './police-structure.i18n';

/**
 * /police/structure/:slug — one unit of the official structure (a zone,
 * range, police district, commissionerate, wing or unit) on
 * `ui-detail-page`: breadcrumb through its chain of command (State HQ › Zone
 * › Range › District), header with kind + head-rank badges and the source
 * page, KPI strip (mapped stations, live offices, officers on record, sub-
 * units), then panels: head of the unit (live holder only when plausible),
 * the full structure of posts its contact page lists (or, for a unit without
 * a page of its own, the posts other official pages list for it), sanctioned
 * posts, published figures, sub-units and the live offices; the rail carries
 * the chain of command.
 */
@Component({
  selector: 'app-police-structure-node',
  imports: [
    FollowDistrictComponent,
    RouterLink, DecimalPipe, HlmBadge, HlmButton, DisplayCasePipe, AsyncComponent, SourceNoteComponent,
    DataTableComponent, DataTableCellDirective, BreadcrumbComponent, DetailPageComponent, ListCardComponent,
    PageHeaderComponent, PanelComponent, StatTileComponent, PoliceChainComponent, PoliceHierarchyComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Police structure')">
      <ui-breadcrumb [items]="crumbs()" />

      <ui-async class="dt-content" [state]="state()" [skeletonRows]="6" [errorText]="error()"
        [emptyText]="i18n.t('This unit is not in the published structure.')" (retry)="load(slug())">
        @if (node(); as n) {
          <ui-page-header class="dt-head" [title]="n.name">
            <div meta class="dt-badges">
              <span hlmBadge variant="secondary">{{ i18n.t(kindLabel(n.kind)) }}</span>
              @if (n.abbr) { <span hlmBadge variant="outline">{{ n.abbr }}</span> }
              @if (n.headRank) { <span hlmBadge variant="outline">{{ i18n.t('Headed by') }} {{ n.headRank }}</span> }
            </div>
            <ui-source-note meta [asOfLabel]="i18n.t('Data to')" [asOf]="n.source.dataTo" [sources]="unitSources()" />
            @if (n.officeId) {
              <a actions hlmBtn variant="outline" size="sm" class="dt-link" [routerLink]="['/police/offices', n.officeId]">{{ i18n.t('Police office') }}</a>
            }
            @if (n.kind === 'district' && n.districtName; as name) { <app-follow-district actions class="dt-link" [district]="districtRef(name)" /> }
            @if (n.kind === 'district' && n.districtId) {
              <a actions hlmBtn variant="outline" size="sm" class="dt-link" routerLink="/police/stations" [queryParams]="{ districtId: n.districtId }">{{ i18n.t('Police stations') }}</a>
            }
          </ui-page-header>

          <div class="dt-kpis" role="group" [attr.aria-label]="n.name">
            <ui-stat-tile wrap [value]="n.stationCount || '—'" [label]="i18n.t('Mapped police stations')" />
            <ui-stat-tile wrap [value]="n.children.length || '—'" [label]="i18n.t('Sub-units')" />
            <ui-stat-tile wrap [value]="n.officeCount || '—'" [label]="i18n.t('Offices on police.tn.gov.in')" />
            <ui-stat-tile wrap [value]="n.officerCount ? (n.officerCount | number) : '—'" [label]="i18n.t('Officers on record')" />
          </div>

          <div class="dt-body">
            <div class="dt-main">
              @if (n.summary) {
                <ui-panel [level]="2" [title]="i18n.t('About this unit')"><p class="sn-text">{{ i18n.t(n.summary) }}</p></ui-panel>
              }

              <ui-panel [level]="2" [title]="i18n.t('Head of this unit')">
                @if (n.head; as h) {
                  <ui-list-card dense [title]="h.name | displayCase" [description]="h.designation | displayCase" [level]="3"
                    [link]="h.unitId ? ['/police/offices', h.unitId] : null" [chevron]="!!h.unitId">
                    <ng-container badges>
                      @if (h.rankAbbr) { <span hlmBadge variant="secondary">{{ h.rankAbbr }}</span> }
                      @if (h.dateNotPublished) { <span hlmBadge variant="outline">{{ i18n.t('Posting date not published') }}</span> }
                    </ng-container>
                    <ng-container meta><span>{{ i18n.t('Post') }}: {{ n.headTitle ? i18n.t(n.headTitle) : (h.designation | displayCase) }}</span></ng-container>
                  </ui-list-card>
                } @else if (n.headTitle) {
                  <p class="sn-text"><strong>{{ i18n.t(n.headTitle) }}</strong>
                    @if (n.headVacant) { <span hlmBadge variant="pending">{{ i18n.t('Vacant') }}</span> }</p>
                  <p class="sn-muted">{{ n.headVacant ? i18n.t('police.tn.gov.in lists this post as vacant.') : i18n.t('Officer not published: the official portal does not list a clear holder of this post.') }}</p>
                } @else {
                  <p class="sn-muted">{{ i18n.t('The note does not state who heads this unit.') }}</p>
                }
                @if (n.head; as h) {
                  <ui-source-note foot compact [asOf]="h.asOf" [asOfLabel]="h.dateNotPublished ? i18n.t('Read on') : ''"
                    [sources]="[{ label: h.sourceLabel || 'police.tn.gov.in', href: h.source }]"
                    [coverage]="h.dateNotPublished
                      ? i18n.t('Listed in the official directory linked here, which does not publish when the officer took up the post. The date shown is when NammaTN last read it.')
                      : h.curated
                      ? i18n.t('Named in the official record linked here; the date is that record’s own last-updated date.')
                      : i18n.t(headCoverage())" />
                }
              </ui-panel>

              @if (n.hierarchy; as h) {
                <app-police-hierarchy [data]="h" />
              } @else if (otherOfficers().length) {
                <ui-panel [level]="2" [title]="i18n.t('Posts in this unit')" [count]="otherOfficers().length">
                  <ui-data-table [columns]="officerColumns()" [rows]="otherOfficers()" [rowKey]="officerKey" [caption]="i18n.t('Posts in this unit')" [paginate]="otherOfficers().length > 20">
                    <ng-template uiCell="name" let-row>
                      @if (row.vacant) { <span hlmBadge variant="pending">{{ i18n.t('Vacant') }}</span> }
                      @else { {{ row.name ? (row.name | displayCase) : i18n.t('Not named') }} }
                    </ng-template>
                  </ui-data-table>
                  <ui-source-note foot compact [asOf]="otherOfficers()[0].asOf" [sources]="[{ label: 'police.tn.gov.in', href: 'https://www.police.tn.gov.in' }]"
                    [coverage]="i18n.t('Designations are shown as police.tn.gov.in words them.')" />
                </ui-panel>
              }

              @if (n.posts.length) {
                <ui-panel [level]="2" [title]="i18n.t('Sanctioned posts')" [count]="n.posts.length">
                  <ui-data-table [columns]="postColumns()" [rows]="n.posts" [rowKey]="postKey" [caption]="i18n.t('Sanctioned posts')" [paginate]="false">
                    <ng-template uiCell="title" let-row>{{ i18n.t(row.title) }}</ng-template>
                    <ng-template uiCell="sanctioned" let-row>{{ row.sanctioned ?? i18n.t('Not published') }}</ng-template>
                  </ui-data-table>
                  <ui-source-note foot compact [sources]="postSources()" />
                </ui-panel>
              }

              @if (n.facts.length) {
                <ui-panel [level]="2" [title]="i18n.t('Published figures')" [count]="n.facts.length">
                  <dl class="sn-facts">
                    @for (f of n.facts; track f.label) {
                      <div><dt>{{ i18n.t(f.label) }}</dt><dd>{{ factValue(f.value) }} <span class="sn-page">{{ i18n.t('p.') }} {{ f.page }}</span></dd></div>
                    }
                  </dl>
                </ui-panel>
              }

              @if (n.children.length) {
                <ui-panel [level]="2" [title]="i18n.t('Sub-units')" [count]="n.children.length">
                  <ul class="sn-list">
                    @for (c of n.children; track c.slug) {
                      <li>
                        <ui-list-card dense chevron [title]="c.name" [link]="['/police/structure', c.slug]" [level]="3">
                          <ng-container badges>
                            @if (c.headRank) { <span hlmBadge variant="secondary">{{ c.headRank }}</span> }
                            @if (c.abbr) { <span hlmBadge variant="outline">{{ c.abbr }}</span> }
                          </ng-container>
                          <ng-container meta>
                            @if (c.head; as h) { <span>{{ h.rankAbbr }} · {{ h.name | displayCase }}</span> }
                            @else if (c.headTitle) { <span>{{ i18n.t(c.headTitle) }} · {{ i18n.t(c.headVacant ? 'Vacant' : 'officer not published') }}</span> }
                            @if (c.subDivisions?.length) { <span>{{ i18n.tf('{n} sub-divisions', { n: c.subDivisions.length }) }}</span> }
                          </ng-container>
                          @if (c.stationCount) {
                            <ng-container stats><span><strong>{{ c.stationCount }}</strong> {{ i18n.t('mapped stations') }}</span></ng-container>
                          }
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                </ui-panel>
              }

              @if (n.offices.length) {
                <ui-panel [level]="2" [title]="i18n.t('Offices on police.tn.gov.in')" [count]="n.offices.length"
                  [description]="i18n.t('Live offices from the official citizen portal mapped to this unit by their official ID.')">
                  <ul class="sn-list">
                    @for (o of n.offices; track o.id) {
                      <li>
                        <ui-list-card dense chevron [title]="o.name | displayCase" [link]="['/police/offices', o.id]" [level]="3">
                          <ng-container stats><span><strong>{{ o.officerCount }}</strong> {{ i18n.t('officers') }}</span></ng-container>
                        </ui-list-card>
                      </li>
                    }
                  </ul>
                </ui-panel>
              }
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Chain of command')">
              <app-police-chain [slug]="n.slug" />
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    .sn-text { margin: 0; color: var(--text-primary); line-height: var(--ds-text-body-leading); }
    .sn-muted { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .sn-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .sn-facts { margin: 0; display: grid; grid-template-columns: repeat(auto-fit, minmax(min(12rem, 100%), 1fr)); gap: var(--ds-space-sm) var(--ds-space-md); }
    .sn-facts div { min-width: 0; }
    .sn-facts dt { font-size: var(--ds-text-meta); color: var(--text-muted); }
    .sn-facts dd { margin: 0; font-weight: 650; color: var(--text-primary); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
    .sn-page { font-weight: 400; font-size: var(--ds-text-micro); color: var(--text-muted); }
  `],
})
export class PoliceStructureNodeComponent {
  readonly districtRef = districtRef;
  protected readonly i18n = injectPoliceStructureI18n();
  private readonly police = inject(PoliceService);
  private readonly meta = inject(MetaService);

  protected readonly slug = toSignal(inject(ActivatedRoute).paramMap.pipe(map((p) => p.get('slug') ?? '')), { initialValue: '' });
  protected readonly node = signal<PoliceStructureNode | null>(null);
  protected readonly error = signal('');
  private readonly missing = signal(false);
  protected readonly state = computed<AsyncState>(() =>
    this.error() ? 'error' : this.missing() ? 'empty' : this.node() ? 'ready' : 'loading');

  protected readonly unitSources = computed(() => {
    const n = this.node();
    if (!n) return [];
    return [
      { label: `${this.i18n.t('Police Policy Note 2026-27')}, ${this.i18n.t('page')} ${n.sourcePage}`, href: n.source.url },
      ...(n.references ?? []).map((ref) => ({ label: this.i18n.t(ref.label), href: ref.url })),
    ];
  });

  protected readonly postSources = computed(() => {
    const n = this.node();
    if (!n?.posts.length) return [];
    const reference = n.postsReference;
    const title = this.i18n.t(reference?.label ?? 'Police Policy Note 2026-27');
    const pages = [...new Set(n.posts.map((post) => post.sourcePage))].join(', ');
    return [{ label: `${title}, ${this.i18n.t('page')} ${pages}`, href: reference?.url ?? n.source.url }];
  });

  /** Officers besides the head, who has a card of their own. */
  protected readonly otherOfficers = computed(() => {
    const n = this.node();
    const h = n?.head;
    return (n?.officers ?? []).filter((o) => !h || o.name !== h.name || o.designation !== h.designation);
  });

  /** How the head was picked from the official listing. */
  protected readonly headCoverage = computed(() => {
    const n = this.node();
    const h = n?.head;
    if (!n?.officers?.length || !h) return 'The senior-most officer the official portal lists in this post’s rank for this unit.';
    const sameRank = !n.headRank || !h.rankAbbr || n.headRank.split('/').includes(h.rankAbbr) || (n.headRank === 'SP' && h.rankAbbr === 'AIG');
    return sameRank
      ? 'The officer police.tn.gov.in lists for this post on its public contact pages.'
      : 'The senior-most officer police.tn.gov.in lists for this unit. The Policy Note gives a different rank for the head post.';
  });

  protected readonly crumbs = computed(() => {
    const n = this.node();
    const items: { label: string; link?: string | unknown[] }[] = [
      { label: this.i18n.t('Police directory'), link: '/government/police' },
      { label: this.i18n.t('How Tamil Nadu Police is organised'), link: '/police/structure' },
    ];
    if (n) {
      for (const c of n.chain) if (c.kind !== 'state_hq') items.push({ label: c.name, link: ['/police/structure', c.slug] });
      items.push({ label: n.name });
    }
    return items;
  });

  protected readonly postColumns = computed<DataTableColumn<PoliceOrgPost>[]>(() => [
    { key: 'title', header: this.i18n.t('Post') },
    { key: 'rank', header: this.i18n.t('Rank') },
    { key: 'sanctioned', header: this.i18n.t('Sanctioned'), align: 'end' },
  ]);
  protected readonly postKey = (p: PoliceOrgPost) => p.title;

  protected readonly officerColumns = computed<DataTableColumn<PoliceOrgOfficer>[]>(() => [
    { key: 'designation', header: this.i18n.t('Post') },
    { key: 'name', header: this.i18n.t('Officer') },
  ]);
  protected readonly officerKey = (o: PoliceOrgOfficer) => `${o.designation}|${o.name}`;

  constructor() {
    effect(() => this.load(this.slug()));
  }

  load(slug: string): void {
    if (!slug) return;
    this.node.set(null);
    this.error.set('');
    this.missing.set(false);
    this.police.structureNode(slug).subscribe({
      next: (n) => {
        this.node.set(n);
        this.meta.set(policeStructureNodeMeta(n, this.i18n));
      },
      error: (e: { status?: number }) => {
        if (e?.status === 404) this.missing.set(true);
        else this.error.set(this.i18n.t('Could not load the police structure.'));
      },
    });
  }

  protected kindLabel(kind: string): string {
    return policeKindLabel(kind);
  }
  protected factValue(v: unknown): string {
    return typeof v === 'number' ? v.toLocaleString('en-US') : this.i18n.t(String(v));
  }
}
