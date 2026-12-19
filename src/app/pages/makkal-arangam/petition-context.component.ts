import { ChangeDetectionStrategy, Component, computed, inject, input, signal } from '@angular/core';
import { takeUntilDestroyed, toObservable } from '@angular/core/rxjs-interop';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { BadgeVariants } from '@spartan-ng/helm/badge';
import { catchError, map, of, switchMap } from 'rxjs';
import { displayStatusMeta } from '../../core/issues/issue.models';
import {
  PetitionContext, PetitionContextLink, PetitionContextPanel, PetitionDecider, PetitionService, SimilarPetition,
} from '../../core/petitions/petition.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent, formatAsOf, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { PanelComponent } from '../../ui/panel.component';
import { linkKindLabel, linkRelationLabel, linkStatusLabel } from './petition-links';
import { districtCountLabel } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

/** An in-app link from the API ("/assemblies?district=Madurai") as router inputs. */
export interface RouterTarget {
  path: string;
  query: Record<string, string> | null;
}

export function routerTarget(link: string | null | undefined): RouterTarget | null {
  if (!link || !link.startsWith('/') || link.startsWith('//')) return null;
  const [path, search = ''] = link.split('?', 2);
  const params = new URLSearchParams(search);
  const query: Record<string, string> = {};
  params.forEach((v, k) => (query[k] = v));
  return { path, query: Object.keys(query).length ? query : null };
}

/** The badge colour of a report's public status. */
const REPORT_VARIANT: Record<string, BadgeVariants['variant']> = {
  unverified: 'reported', verified: 'verified', disputed: 'critical',
  fix_pending: 'pending', fix_disputed: 'disputed', resolved: 'resolved',
};

/** Where each kind of decider comes from, as the source note names it. */
const DECIDER_SOURCE: Record<string, string> = {
  department: 'Department directory',
  minister: 'Council of Ministers',
  collector: 'District Collectors',
  mlas: 'Legislative Assembly',
};

const ROLE_LABEL: Record<string, string> = {
  department: 'Department', minister: 'Minister', collector: 'District Collector', mlas: 'MLAs',
};

type Row = readonly string[];

/** One official table, ready for `ui-data-table` in the reader's language. */
interface PanelView {
  panel: PetitionContextPanel;
  title: string;
  columns: DataTableColumn<Row>[];
  rows: Row[];
  sources: SourceLink[];
  coverage: string;
}

/** One approved official link, ready for a `ui-list-card` and its source line. */
interface LinkView {
  link: PetitionContextLink;
  title: string;
  kind: string;
  target: RouterTarget | null;
  meta: string[];
  sources: SourceLink[];
}

/**
 * The information page under a petition (`GET /petitions/{id}/context`):
 * who decides, official records about its topic in its place, related
 * petitions and public reports — so a citizen can judge whether to sign.
 * Official links an admin approved (a facility, scheme, commitment, Policy
 * Note table or official page) sit under "Official information", each with
 * its official source and date.
 * Loaded lazily (`@defer (on viewport)`) from the petition page. Every
 * section is a level-2 `ui-panel` under the page's h1; each official table
 * carries its as-of date and official source. A petition the viewer may not
 * see (404) shows nothing.
 *
 *   <app-petition-context [petitionId]="p.id" />
 */
@Component({
  selector: 'app-petition-context',
  imports: [AsyncComponent, DataTableComponent, HlmBadge, ListCardComponent, PanelComponent, SourceNoteComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'pc' },
  template: `
    @if (state() !== 'empty') {
      <ui-async [state]="state()" [skeletonRows]="4" [errorText]="i18n.t('Could not load the official information.')" (retry)="reload()">
        @if (context(); as c) {
          <ui-panel [title]="i18n.t('Who decides')" [level]="2"
            [description]="i18n.t('The offices that can act on what this petition asks, from official directories.')">
            @if (c.decides.length) {
              <ul class="pc-list">
                @for (d of c.decides; track $index) {
                  <li>
                    <ui-list-card dense [level]="3" [title]="deciderName(d)"
                      [link]="target(d.link)?.path ?? null" [queryParams]="target(d.link)?.query ?? null">
                      <ng-container badges><span hlmBadge variant="outline">{{ i18n.t(roleLabel(d.role)) }}</span></ng-container>
                      <ng-container meta>
                        @if (deciderDetail(d); as detail) { <span>{{ detail }}</span> }
                        @if (d.asOf) { <span>{{ i18n.tf('As of {date}', { date: asOf(d.asOf) }) }}</span> }
                      </ng-container>
                    </ui-list-card>
                  </li>
                }
              </ul>
            } @else {
              <p class="pc-empty">{{ i18n.t('No official record linked yet') }}</p>
            }
            @if (deciderSources().length) { <ui-source-note foot compact [sources]="deciderSources()" /> }
          </ui-panel>

          <ui-panel [title]="i18n.t('Official information')" [level]="2"
            [description]="i18n.t('Counts from official government records for the place of this petition.')">
            @for (v of panels(); track $index) {
              <ui-panel plain [title]="v.title" [level]="3">
                <ui-data-table [columns]="v.columns" [rows]="v.rows" [caption]="v.title" [pageSize]="10"
                  [pageSizes]="[10, 25, 50]" [paginate]="v.rows.length > 10" [emptyText]="i18n.t('No official record linked yet')" />
                <ui-source-note foot compact [asOf]="v.panel.asOf" [sources]="v.sources" [coverage]="v.coverage" />
              </ui-panel>
            }
            @if (links().length) {
              <ui-panel plain [title]="i18n.t('Official links')" [level]="3"
                [description]="i18n.t('Records and pages a NammaTN admin checked and linked to this petition.')">
                <ul class="pc-list">
                  @for (l of links(); track l.link.id) {
                    <li class="pc-link">
                      <ui-list-card dense [level]="4" [title]="l.title"
                        [link]="l.target?.path ?? null" [queryParams]="l.target?.query ?? null">
                        <ng-container badges><span hlmBadge variant="outline">{{ l.kind }}</span></ng-container>
                        <ng-container meta>
                          @for (m of l.meta; track $index) { <span>{{ m }}</span> }
                        </ng-container>
                      </ui-list-card>
                      <ui-source-note foot compact [asOf]="l.link.asOf || null" [sources]="l.sources" />
                    </li>
                  }
                </ul>
              </ui-panel>
            }
            @if (!panels().length && !links().length) {
              <p class="pc-empty">{{ i18n.t('No official record linked yet') }}</p>
            }
          </ui-panel>

          <ui-panel [title]="i18n.t('Related petitions')" [level]="2"
            [description]="i18n.t('Petitions on the same topic or department, from the same place first.')">
            @if (c.petitions.length) {
              <ul class="pc-list">
                @for (p of c.petitions; track p.id) {
                  <li>
                    <ui-list-card dense [level]="3" [title]="p.title" [link]="['/makkal-arangam', p.id]">
                      <ng-container meta>
                        @if (place(p); as where) { <span>{{ where }}</span> }
                        <span>{{ p.signatureCount }} {{ i18n.t(p.signatureCount === 1 ? 'signature' : 'signatures') }}</span>
                      </ng-container>
                    </ui-list-card>
                  </li>
                }
              </ul>
            } @else {
              <p class="pc-empty">{{ i18n.t('No related petitions yet.') }}</p>
            }
          </ui-panel>

          <ui-panel [title]="i18n.t('Public reports')" [level]="2"
            [description]="i18n.t('The newest public reports for this department in this place.')">
            @if (c.reports.length) {
              <ul class="pc-list">
                @for (r of c.reports; track r.id) {
                  <li>
                    <ui-list-card dense [level]="3" [title]="r.title" [link]="['/issues', r.id]">
                      <ng-container badges>
                        <span hlmBadge [variant]="reportVariant(r.status)">{{ i18n.t(reportLabel(r.status)) }}</span>
                      </ng-container>
                    </ui-list-card>
                  </li>
                }
              </ul>
            } @else {
              <p class="pc-empty">{{ i18n.t('No public reports here yet.') }}</p>
            }
          </ui-panel>
        }
      </ui-async>
    }
  `,
  styles: [`
    :host { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    ui-async { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
    .pc-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .pc-link { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .pc-empty { margin: 0; font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
  `],
})
export class PetitionContextComponent {
  protected readonly i18n = injectPetitionsI18n();
  private readonly api = inject(PetitionService);

  readonly petitionId = input.required<number>();

  readonly context = signal<PetitionContext | null>(null);
  /** 'empty' means the server will not show this petition: render nothing. */
  readonly state = signal<AsyncState>('loading');
  private readonly version = signal(0);

  /** Each official table in the reader's language. */
  readonly panels = computed<PanelView[]>(() => {
    const c = this.context();
    if (!c) return [];
    const ta = this.i18n.lang() === 'ta';
    return c.panels.map((panel) => {
      const columns: DataTableColumn<Row>[] = panel.columns.map((col, i) => ({
        key: `c${i}`,
        header: this.i18n.pick(col.label, col.labelLocal),
        sortable: true,
        align: col.numeric ? 'end' : 'start',
        value: (row: Row) => (col.numeric ? Number(row[i]) : row[i]),
      }));
      const rows = (ta && panel.rowsLocal?.length === panel.rows.length ? panel.rowsLocal : panel.rows) as Row[];
      const sources: SourceLink[] = [];
      if (panel.sourceUrl?.startsWith('https://')) sources.push({ label: this.i18n.t(panel.sourceName), href: panel.sourceUrl });
      const dir = routerTarget(panel.link);
      if (dir) sources.push({ label: this.i18n.t('Full directory'), link: dir.path, queryParams: dir.query });
      return {
        panel, columns, rows, sources,
        title: this.i18n.pick(panel.title, panel.titleLocal),
        coverage: panel.truncated ? this.i18n.tf('Showing the first {n} records. The full directory has the rest.', { n: panel.rows.length }) : '',
      };
    });
  });

  /** The approved official links in the reader's language. */
  readonly links = computed<LinkView[]>(() => (this.context()?.links ?? []).map((link) => {
    const meta = [this.i18n.t(linkRelationLabel(link.relation))];
    if (link.place) meta.push(this.i18n.pick(link.place, link.placeLocal));
    if (link.status) meta.push(this.i18n.t(linkStatusLabel(link.status)));
    if (link.target) meta.push(this.i18n.tf('Target: {target}', { target: link.target }));
    if (link.page) meta.push(this.i18n.tf('Page {page}', { page: link.page }));
    const sources: SourceLink[] = [];
    if (link.sourceUrl?.startsWith('https://')) {
      sources.push({ label: link.sourceTitle || this.i18n.t('Official source'), href: link.sourceUrl });
    }
    // A Policy Note table or a bare page opens the official document itself.
    if (link.url?.startsWith('https://') && link.url !== link.sourceUrl) {
      sources.push({ label: this.i18n.t('Open the document'), href: link.url });
    }
    return {
      link, meta, sources,
      title: this.i18n.pick(link.title, link.titleLocal),
      kind: this.i18n.t(linkKindLabel(link.kind)),
      target: routerTarget(link.url),
    };
  }));

  /** One source per kind of decider, linking the official directory. */
  readonly deciderSources = computed<SourceLink[]>(() => {
    const seen = new Set<string>();
    const out: SourceLink[] = [];
    for (const d of this.context()?.decides ?? []) {
      const label = DECIDER_SOURCE[d.role];
      if (!label || seen.has(label) || !d.sourceUrl?.startsWith('https://')) continue;
      seen.add(label);
      out.push({ label: this.i18n.t(label), href: d.sourceUrl });
    }
    return out;
  });

  constructor() {
    const request = computed(() => ({ id: this.petitionId(), version: this.version() }));
    toObservable(request).pipe(
      switchMap(({ id }) => {
        if (this.context() === null) this.state.set('loading');
        return this.api.context(id).pipe(
          map((context) => ({ context, status: 200 })),
          catchError((e) => of({ context: null, status: Number(e?.status) || 0 })),
        );
      }),
      takeUntilDestroyed(),
    ).subscribe(({ context, status }) => {
      this.context.set(context);
      this.state.set(context ? 'ready' : status === 404 ? 'empty' : 'error');
    });
  }

  reload(): void {
    this.state.set('loading');
    this.version.update((v) => v + 1);
  }

  protected target(link: string): RouterTarget | null {
    return routerTarget(link);
  }

  protected roleLabel(role: string): string {
    return ROLE_LABEL[role] ?? role;
  }

  protected deciderName(d: PetitionDecider): string {
    if (d.role !== 'mlas') return this.i18n.pick(d.name, d.nameLocal);
    if (!d.place) return this.i18n.t('MLAs of all of Tamil Nadu');
    return this.i18n.tf('MLAs of {district} district', { district: this.i18n.pick(d.place, d.placeLocal) });
  }

  protected deciderDetail(d: PetitionDecider): string {
    switch (d.role) {
      case 'minister': return d.office ?? '';
      case 'collector': return this.i18n.tf('District Collector, {district}', { district: this.i18n.pick(d.place ?? '', d.placeLocal) });
      case 'mlas': return d.count ? this.i18n.tf('{count} constituencies', { count: d.count }) : '';
      default: return '';
    }
  }

  protected asOf(date: string): string {
    return formatAsOf(date, this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN');
  }

  protected place(p: SimilarPetition): string {
    if (p.districtCount) return districtCountLabel(p.districtCount, this.i18n);
    return p.statewide ? this.i18n.t('Statewide') : this.i18n.pick(p.districtName, p.districtNameLocal);
  }

  protected reportLabel(status: string): string {
    return displayStatusMeta(status).label;
  }

  protected reportVariant(status: string): BadgeVariants['variant'] {
    return REPORT_VARIANT[status] ?? 'secondary';
  }
}
