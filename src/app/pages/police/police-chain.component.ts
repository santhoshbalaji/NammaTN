import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { DatePipe } from '@angular/common';
import { toObservable, toSignal } from '@angular/core/rxjs-interop';
import { RouterLink } from '@angular/router';
import { catchError, map, of, switchMap } from 'rxjs';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { PoliceOrgUnit, PoliceStationSubDivision, PoliceStructureNode } from '../../core/police/police.models';
import { PoliceService } from '../../core/police/police.service';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { DisplayCasePipe } from '../../ui/display-text';
import { PanelComponent } from '../../ui/panel.component';
import { injectPoliceStructureI18n, policeKindLabel } from './police-structure.i18n';

/**
 * "Chain of command" panel for a station, office or district: the record (a
 * station, optional) → its sub-division (optional) → its police district / commissionerate → range → zone
 * → the DGP / Head of Police Force, each step linked to its structure page,
 * with its head rank and — only when the official portal data has a
 * plausible holder — the officer's name. Fed by `/police/structure/{slug}`.
 * With no slug (the record is not mapped yet) it says so and links to the
 * structure page instead of guessing.
 */
@Component({
  selector: 'app-police-chain',
  imports: [RouterLink, DatePipe, HlmBadge, DisplayCasePipe, PanelComponent, SourceNoteComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-panel [title]="i18n.t(title() || 'Chain of command')" [level]="level()"
      [description]="slug() ? i18n.t('Who this reports to, up to the head of Tamil Nadu Police.') : ''">
      @if (!slug()) {
        <p class="pc-empty">
          {{ i18n.t(emptyText()) }}
          <a routerLink="/police/structure" class="pc-link">{{ i18n.t('How Tamil Nadu Police is organised') }}</a>
        </p>
      } @else if (node(); as n) {
        <ol class="pc-chain" [attr.aria-label]="i18n.t('Chain of command')">
          @if (leaf()) {
            <li class="pc-step pc-step--leaf"><span class="pc-name">{{ leaf() | displayCase }}</span>
              @if (leafStation(); as s) {
                <p class="pc-head">{{ i18n.t('Officer in charge') }} · @if (s.officer) { {{ s.officer | displayCase }} } @else { <span class="pc-muted">{{ i18n.t(s.vacant ? 'Vacant' : 'Not named') }}</span> }</p>
              }
            </li>
          }
          @if (subDivision(); as d) {
            <li class="pc-step">
              <div class="pc-line">
                <span class="pc-name">{{ d.name | displayCase }}</span>
                <span class="pc-kind">{{ i18n.t(d.special ? 'Special wing' : 'Sub-division') }}</span>
              </div>
              @for (o of d.officers; track $index) {
                <p class="pc-head">{{ o.rankAbbr || (o.post | displayCase) }} · @if (o.name) { {{ o.name | displayCase }} } @else { <span class="pc-muted">{{ i18n.t(o.vacant ? 'Vacant' : 'Not named') }}</span> }</p>
              }
            </li>
          }
          @for (s of steps(); track s.slug; let first = $first) {
            <li class="pc-step" [class.pc-step--current]="first && !leaf()">
              <div class="pc-line">
                <a class="pc-link pc-name" [routerLink]="s.slug === 'tn-police' ? '/police/structure' : ['/police/structure', s.slug]">{{ s.name }}</a>
                @if (s.headRank) { <span hlmBadge variant="secondary">{{ s.headRank }}</span> }
                <span class="pc-kind">{{ i18n.t(kindLabel(s.kind)) }}</span>
              </div>
              @if (s.head; as h) {
                <p class="pc-head">{{ h.rankAbbr || (h.designation | displayCase) }} · {{ h.name | displayCase }}
                  <span class="pc-asof">(@if (h.dateNotPublished) { {{ i18n.t('posting date not published') }} · {{ i18n.t('read on') }} } @else { {{ i18n.t('as of') }} } {{ h.asOf | date: 'd MMM y' }}@if (h.curated) { · {{ h.sourceLabel }} })</span></p>
              } @else if (s.headTitle) {
                <p class="pc-head">{{ i18n.t(s.headTitle) }} · <span class="pc-muted">{{ i18n.t(s.headVacant ? 'Vacant' : 'officer not published') }}</span></p>
              }
            </li>
          }
        </ol>
      } @else if (failed()) {
        <p class="pc-empty">{{ i18n.t('Could not load the chain of command.') }}</p>
      } @else {
        <p class="pc-empty" aria-busy="true">{{ i18n.t('Loading…') }}</p>
      }
      @if (slug() && node(); as n) {
        <ui-source-note foot compact [asOfLabel]="i18n.t('Data to')" [asOf]="n.source.dataTo"
          [sources]="[{ label: i18n.t('Police Policy Note 2026-27, Home Department'), href: n.source.url }, { label: 'police.tn.gov.in', href: n.source.liveSource }]"
          [coverage]="i18n.t('Ranks are from the policy note; officer names only where the official portal lists a plausible holder.')" />
      }
    </ui-panel>
  `,
  styles: [`
    :host { display: block; min-width: 0; }
    .pc-chain { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; }
    .pc-step { position: relative; padding: 0 0 var(--ds-space-sm) 1.25rem; min-width: 0; }
    .pc-step:last-child { padding-bottom: 0; }
    /* The connector: a dot per step joined by a hairline. */
    .pc-step::before {
      content: ''; position: absolute; left: 0.2rem; top: 0.45rem; width: 0.5rem; height: 0.5rem;
      border-radius: 999px; background: var(--surface-card); border: 2px solid var(--border-strong);
    }
    .pc-step::after {
      content: ''; position: absolute; left: 0.43rem; top: 1rem; bottom: 0; width: 1px; background: var(--border-default);
    }
    .pc-step:last-child::after { display: none; }
    .pc-step--current::before, .pc-step--leaf::before { border-color: var(--brand); background: var(--brand); }
    .pc-line { display: flex; flex-wrap: wrap; align-items: center; gap: 0.25rem var(--ds-space-xs); min-width: 0; }
    .pc-name { font-weight: 650; color: var(--text-primary); overflow-wrap: anywhere; }
    .pc-link { color: var(--text-brand); font-weight: 600; text-decoration: none; min-height: 1.5rem; }
    .pc-link:hover { text-decoration: underline; }
    .pc-link:focus-visible { outline: none; border-radius: var(--ds-radius-sm); box-shadow: var(--focus-ring); }
    .pc-kind { font-size: var(--ds-text-meta); color: var(--text-muted); }
    .pc-head { margin: 0.1rem 0 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .pc-asof, .pc-muted { color: var(--text-muted); }
    .pc-empty { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .pc-empty .pc-link { margin-left: 0.25rem; }
  `],
})
export class PoliceChainComponent {
  protected readonly i18n = injectPoliceStructureI18n();
  private readonly police = inject(PoliceService);

  /** Structure slug of the record's police district / commissionerate (or the district's own node). */
  readonly slug = input<string | null | undefined>(null);
  /** The record itself as the first step (e.g. the station's name). */
  readonly leaf = input('');
  /** The sub-division the record sits in, between it and its district. */
  readonly subDivision = input<PoliceStationSubDivision | null | undefined>(null);
  /** Panel title (English key; translated here). */
  readonly title = input('');
  readonly level = input<2 | 3 | 4>(2);
  /** Shown when there is no slug (English key). */
  readonly emptyText = input('Not yet mapped to a police district or commissionerate.');

  private readonly result = toSignal(
    toObservable(this.slug).pipe(
      switchMap((s) => (s ? this.police.structureNode(s).pipe(map((n) => ({ n, err: false })), catchError(() => of({ n: null, err: true }))) : of(null))),
    ),
    { initialValue: null },
  );
  protected readonly node = computed<PoliceStructureNode | null>(() => this.result()?.n ?? null);
  protected readonly failed = computed(() => !!this.result()?.err);

  /** The station's own row on the contact page, when it names or vacates the post. */
  protected readonly leafStation = computed(() => this.subDivision()?.station ?? null);

  /** The node first, then its chain from the nearest parent up to the State HQ. */
  protected readonly steps = computed<PoliceOrgUnit[]>(() => {
    const n = this.node();
    if (!n) return [];
    return [n as PoliceOrgUnit, ...[...n.chain].reverse()];
  });

  protected kindLabel(kind: string): string {
    return policeKindLabel(kind);
  }
}
