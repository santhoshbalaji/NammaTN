import { ChangeDetectorRef, Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideArrowRight, LucideExternalLink, LucideMapPin, LucideMegaphone, LucideZap } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { MINNAGAM, POWER_LINKS } from '../../core/energy/power-help';
import { AreaLinksComponent } from '../../shared/area/area-links.component';
import { FollowDistrictComponent, districtRef } from '../../shared/area/follow-district.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { CallButtonComponent } from '../../ui/call-button.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, displayCase, distinctParts } from '../../ui/display-text';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { MetaService } from '../../core/meta/meta.service';
import { isPlaceholderName, substationMeta } from '../../core/meta/page-meta';
import { EnergyPortalService } from '../energy-portal/energy-portal.service';
import { SubstationDetail } from '../energy-portal/energy-portal.models';

const TA: Readonly<Record<string, string>> = {
  'Power cut? Call Minnagam, day and night': 'மின் தடையா? மின்னகத்தை எந்நேரமும் அழைக்கலாம்',
  'Power cut? What to do': 'மின் தடையா? என்ன செய்யலாம்',
  'See if it is a planned cut': 'திட்டமிட்ட மின் நிறுத்தமா எனப் பாருங்கள்',
  'The electricity board lists the areas and times of planned cuts.': 'திட்டமிட்ட மின் நிறுத்தத்தின் பகுதிகளையும் நேரத்தையும் மின் வாரியம் வெளியிடுகிறது.',
  'Planned power cuts': 'திட்டமிட்ட மின் நிறுத்தங்கள்',
  'Tell the electricity board': 'மின் வாரியத்திடம் தெரிவியுங்கள்',
  'Call Minnagam, its complaint centre, at any hour. Keep your service connection number ready; it is on your bill.':
    'அதன் புகார் மையமான மின்னகத்தை எந்நேரமும் அழைக்கலாம். உங்கள் மின் இணைப்பு எண்ணைத் தயாராக வைத்திருங்கள்; அது மின் கட்டண ரசீதில் இருக்கும்.',
  'Complain online': 'இணையத்தில் புகார் அளிக்கவும்',
  'Happens often? Make it public': 'அடிக்கடி நடக்கிறதா? அனைவரும் அறியச் செய்யுங்கள்',
  'Report it on NammaTN so that everyone can see it. We do not pass it on to the electricity board, so complain there too.':
    'அனைவரும் பார்க்கும்படி நம்ம TN-இல் பதிவு செய்யுங்கள். நாங்கள் அதை மின் வாரியத்துக்கு அனுப்புவதில்லை; எனவே அங்கும் புகார் அளியுங்கள்.',
  'Report a power problem': 'மின்சாரப் பிரச்சினையைப் பதிவு செய்',
  'A wire has fallen or is sparking? Stay far away, keep others away and call Minnagam at once. If someone is hurt, call 112.':
    'மின் கம்பி அறுந்து விழுந்துள்ளதா, தீப்பொறி வருகிறதா? தூரத்தில் இருங்கள், மற்றவர்களையும் நெருங்க விடாதீர்கள்; உடனே மின்னகத்தை அழையுங்கள். யாருக்காவது காயம் என்றால் 112 ஐ அழையுங்கள்.',
  'Checked': 'சரிபார்த்தது',
};

/** Public detail page for one power substation. First what a reader with a power
 *  cut needs: the electricity board's complaint number, planned cuts and how to
 *  report. Beyond the raw grid attributes
 *  it interprets them for a lay reader: the substation's role (transmission vs
 *  distribution), how heavily loaded it is (peak demand vs capacity), its
 *  transformer redundancy, where it draws power from, and its citizen-report
 *  track record — with a path to report a fault here. */
@Component({
  selector: 'app-substation-detail',
  imports: [
    AreaLinksComponent, CallButtonComponent, FollowDistrictComponent, SourceNoteComponent,
    RouterLink, PageHeaderComponent, PanelComponent, StatTileComponent, NoticeComponent, AsyncComponent, BreadcrumbComponent,
    DetailMapComponent, DetailPageComponent, DisplayCasePipe, HlmButton, HlmBadge, LucideArrowRight, LucideExternalLink, LucideMapPin, LucideMegaphone, LucideZap,
  ],
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Substation')">
      <ui-breadcrumb [items]="[{ label: i18n.t('Power & energy'), link: '/energy' }, { label: data()?.name || '' }]" />

      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="2" [errorText]="error()" (retry)="load()">
        @if (data(); as s) {
          <ui-page-header class="dt-head" [title]="s.name | displayCase" [subtitle]="i18n.lang() === 'ta' ? '' : (s.nameLocal || '')">
            @if (s.districtName || s.utility) {
              <p meta class="dt-meta">
                @if (s.districtName) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ placeLine(s.districtName, s.talukName) }}</span> }
                @if (s.utility) { <span><svg lucideZap aria-hidden="true"></svg>{{ s.utility }}</span> }
              </p>
            }
            <div meta class="dt-badges">
              @if (s.voltageKv) { <span hlmBadge variant="brand">{{ s.voltageKv }} kV</span> }
              @if (roleKind(); as role) {
                <span hlmBadge variant="secondary">{{ role === 'transmission' ? i18n.t('Transmission substation') : i18n.t('Distribution substation') }}</span>
              }
            </div>
            <!-- Pre-fills the power-fault report with this substation's place:
                 district, map pin and its name as the location. -->
            @if (s.districtName; as name) { <app-follow-district actions class="dt-link" [district]="districtRef(name)" /> }
            <a actions hlmBtn size="sm" class="dt-primary dt-primary--first" routerLink="/report" [queryParams]="reportParams()">
              <svg lucideMegaphone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Report an issue here') }}
            </a>
          </ui-page-header>

          <ui-call-button [label]="i18n.t('Power cut? Call Minnagam, day and night')" [phone]="minnagam" />

          <!-- Plain-language role -->
          @if (roleKind(); as role) {
            <ui-notice class="dt-notice">
              {{ role === 'transmission'
                ? i18n.t('Carries bulk power across the state at high voltage and steps it down for regional networks.')
                : i18n.t('Steps the voltage down to supply the local feeders that reach homes and businesses.') }}
            </ui-notice>
          }

          <!-- Stat grid: only what the official source publishes for this substation -->
          @if (hasGridFacts()) {
            <div class="dt-kpis" role="group" [attr.aria-label]="s.name | displayCase">
              @if (s.capacityMva != null) { <ui-stat-tile wrap [value]="fmtMva(s.capacityMva)" [label]="i18n.t('Capacity')" /> }
              @if (s.maxDemandMva != null) { <ui-stat-tile wrap [value]="fmtMva(s.maxDemandMva)" [label]="i18n.t('Peak demand')" /> }
              @if (s.transformerCount != null) {
                <ui-stat-tile wrap [value]="s.transformerCount" [label]="i18n.t('Transformers')"
                  [hint]="s.transformerCount ? (s.transformerCount > 1 ? i18n.t('redundant') : i18n.t('single unit')) : ''" />
              }
              @if (s.outFeederCount != null) { <ui-stat-tile wrap [value]="s.outFeederCount" [label]="i18n.t('Outgoing lines')" /> }
              @if (s.openIssues + s.resolvedIssues > 0) {
                <ui-stat-tile wrap [value]="s.openIssues" [label]="i18n.t('Open issues')" [tone]="s.openIssues > 0 ? 'pending' : 'default'" />
                <ui-stat-tile wrap [value]="s.resolvedIssues" [label]="i18n.t('Resolved')" tone="resolved" />
              }
            </div>
          }

          <div class="dt-body">
            <div class="dt-main">
              <!-- What a reader in the dark needs -->
              <ui-panel [title]="i18n.t('Power cut? What to do')" [level]="2">
                <ol class="sd-steps">
                  <li>
                    <strong>{{ i18n.t('See if it is a planned cut') }}</strong>
                    <span>{{ i18n.t('The electricity board lists the areas and times of planned cuts.') }}</span>
                    <a [href]="powerLinks.plannedCuts" target="_blank" rel="noopener noreferrer">{{ i18n.t('Planned power cuts') }} <svg lucideExternalLink aria-hidden="true"></svg></a>
                  </li>
                  <li>
                    <strong>{{ i18n.t('Tell the electricity board') }}</strong>
                    <span>{{ i18n.t('Call Minnagam, its complaint centre, at any hour. Keep your service connection number ready; it is on your bill.') }}</span>
                    <a [href]="'tel:' + minnagam.replace(' ', '')">{{ minnagam }}</a>
                    <a [href]="powerLinks.complaint" target="_blank" rel="noopener noreferrer">{{ i18n.t('Complain online') }} <svg lucideExternalLink aria-hidden="true"></svg></a>
                  </li>
                  <li>
                    <strong>{{ i18n.t('Happens often? Make it public') }}</strong>
                    <span>{{ i18n.t('Report it on NammaTN so that everyone can see it. We do not pass it on to the electricity board, so complain there too.') }}</span>
                    <a hlmBtn variant="outline" size="sm" routerLink="/report" [queryParams]="reportParams()">{{ i18n.t('Report a power problem') }}</a>
                  </li>
                </ol>
                <ui-notice tone="critical">{{ i18n.t('A wire has fallen or is sparking? Stay far away, keep others away and call Minnagam at once. If someone is hurt, call 112.') }}</ui-notice>
                <ui-source-note foot compact [asOfLabel]="i18n.t('Checked')" [asOf]="i18n.lang() === 'ta' ? '1 ஜன. 2027' : '1 Jan 2027'" [sources]="[{ label: 'tnpdcl.org', href: powerLinks.contact }]" />
              </ui-panel>

              <!-- Load / headroom gauge -->
              @if (utilisation() != null) {
                <ui-panel [title]="i18n.t('Peak load vs capacity')" [level]="2">
                  <span actions class="sd-load-pct" [attr.data-band]="loadBand()">{{ utilisation() }}%</span>
                  <div class="sd-bar" aria-hidden="true"><span class="sd-bar-fill" [attr.data-band]="loadBand()" [style.width.%]="barWidth()"></span></div>
                  <p class="sd-note">
                    {{ s.maxDemandMva }} MVA {{ i18n.t('peak demand of') }} {{ s.capacityMva }} MVA {{ i18n.t('installed') }} — {{ headroomNote() }}
                  </p>
                </ui-panel>
              }

              <!-- Powered from (incoming feeders) -->
              @if (s.inFeeders?.length) {
                <ui-panel [title]="i18n.t('Powered from')" [level]="2" [count]="s.inFeeders!.length">
                  <ul class="sd-feeders">
                    @for (f of s.inFeeders; track f) {
                      <li><svg lucideArrowRight class="sd-feeder-arrow" aria-hidden="true"></svg>{{ f }}</li>
                    }
                  </ul>
                </ui-panel>
              }

              @if (s.districtName; as name) { <app-area-links [district]="name" [districtId]="s.districtId" /> }
            </div>

            <aside class="dt-rail" [attr.aria-label]="i18n.t('Location and contact')">
              <ui-panel [title]="i18n.t('Location')" [level]="2">
                <ui-detail-map [lat]="s.latitude" [lng]="s.longitude" [title]="s.name | displayCase" [district]="s.districtName"
                  [emptyText]="i18n.t('Location not yet on record.')" />
              </ui-panel>
              <ui-panel [title]="i18n.t('Responsible authority')" [level]="2">
                <dl class="dt-facts">
                  <div><dt>{{ i18n.t('Maintained by') }}</dt><dd>{{ s.ownerDepartmentName || i18n.t('Energy Department') }}</dd></div>
                  @if (s.utility) { <div><dt>{{ i18n.t('Utility') }}</dt><dd>{{ s.utility }}</dd></div> }
                  @if (s.circleName) { <div><dt>{{ i18n.t('Circle') }}</dt><dd>{{ s.circleName | displayCase }}</dd></div> }
                </dl>
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .sd-load-pct { font-size: var(--ds-text-card-title); font-weight: 700; color: var(--status-resolved-fg); }
    .sd-load-pct[data-band='mid'] { color: var(--status-pending-fg); }
    .sd-load-pct[data-band='high'], .sd-load-pct[data-band='over'] { color: var(--status-critical-fg); }
    .sd-bar { height: 0.5rem; background: var(--surface-muted); border-radius: var(--ds-radius-pill); overflow: hidden; }
    .sd-bar-fill { display: block; height: 100%; border-radius: var(--ds-radius-pill); background: var(--status-resolved-fg); transition: width 0.4s ease; }
    .sd-bar-fill[data-band='mid'] { background: var(--status-pending-fg); }
    .sd-bar-fill[data-band='high'], .sd-bar-fill[data-band='over'] { background: var(--status-critical-fg); }
    .sd-note { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .sd-steps { margin: 0; padding: 0; list-style: none; counter-reset: step; display: flex; flex-direction: column; gap: var(--ds-space-md); }
    .sd-steps li { counter-increment: step; display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-md); position: relative; padding-left: 2.25rem; font-size: var(--ds-text-body); }
    .sd-steps li::before {
      content: counter(step); position: absolute; left: 0; top: 0; display: grid; place-items: center; width: 1.5rem; height: 1.5rem;
      border-radius: var(--ds-radius-pill); background: var(--brand-soft); color: var(--text-brand); font-size: var(--ds-text-meta); font-weight: 700;
    }
    .sd-steps strong, .sd-steps li > span { flex: 1 0 100%; }
    .sd-steps li > span { color: var(--text-secondary); font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); }
    .sd-steps a:not([hlmBtn]) { display: inline-flex; align-items: center; gap: 0.3rem; min-height: 2rem; color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .sd-steps a:not([hlmBtn]):hover { text-decoration: underline; }
    .sd-steps svg { width: 0.85rem; height: 0.85rem; }
    @media (max-width: 767.98px) { .sd-steps a { min-height: 2.75rem; } }
    .sd-feeders { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .sd-feeders li { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-primary); }
    .sd-feeder-arrow { width: 0.85rem; height: 0.85rem; flex-shrink: 0; color: var(--text-muted); }
  `],
})
export class SubstationDetailComponent implements OnInit {
  private readonly energy = inject(EnergyPortalService);
  private readonly route = inject(ActivatedRoute);
  private readonly cdr = inject(ChangeDetectorRef);
  private readonly meta = inject(MetaService);
  readonly i18n = injectDetailI18n();

  protected readonly minnagam = MINNAGAM;
  protected readonly powerLinks = POWER_LINKS;
  protected readonly districtRef = districtRef;

  constructor() {
    this.i18n.extend(TA);
  }

  readonly data = signal<SubstationDetail | null>(null);
  /** Many substations have no published figures; an empty strip says nothing. */
  readonly hasGridFacts = computed(() => {
    const s = this.data();
    return !!s && ([s.capacityMva, s.maxDemandMva, s.transformerCount, s.outFeederCount].some((v) => v != null) || s.openIssues + s.resolvedIssues > 0);
  });
  readonly loading = signal(true);
  readonly error = signal('');
  readonly state = computed<AsyncState>(() => this.loading() ? 'loading' : this.error() ? 'error' : 'ready');

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    if (!id) { this.error.set(this.i18n.t('Substation not found.')); this.loading.set(false); this.meta.noindex(); return; }
    this.loading.set(true);
    this.error.set('');
    this.energy.substation(id).subscribe({
      next: (d) => {
        this.data.set(d);
        this.loading.set(false);
        if (isPlaceholderName(d.name)) this.meta.noindex();
        this.meta.set(substationMeta(d, this.i18n));
        this.cdr.markForCheck();
      },
      error: (e: { status?: number }) => {
        this.error.set(this.i18n.t('Could not load this substation.'));
        this.loading.set(false);
        if (e?.status === 404) this.meta.noindex(); // missing/deactivated; transient errors stay indexable
        this.cdr.markForCheck();
      },
    });
  }

  /** "District · Taluk" with case-insensitive repeats dropped. */
  placeLine(...parts: (string | null | undefined)[]): string {
    return distinctParts(parts).join(' · ');
  }

  /** /report deep link: the power category, pre-filled with this substation's
   *  district, map pin and name (the report form's facility-location prefill). */
  readonly reportParams = computed(() => {
    const s = this.data();
    if (!s) return { category: 'electricity' };
    return {
      category: 'electricity',
      districtId: s.districtId || null,
      lat: s.latitude || null,
      lng: s.longitude || null,
      locationText: displayCase(s.name),
    };
  });

  /** Grid role from voltage: ≥220 kV = transmission backbone, else distribution. */
  readonly roleKind = computed<'transmission' | 'distribution' | ''>(() => {
    const kv = this.data()?.voltageKv;
    if (kv == null) return '';
    return kv >= 220 ? 'transmission' : 'distribution';
  });

  /** Peak-load utilisation (%) where both peak demand and capacity are known. */
  readonly utilisation = computed<number | null>(() => {
    const s = this.data();
    if (!s || s.maxDemandMva == null || !s.capacityMva || s.capacityMva <= 0) return null;
    return Math.round((s.maxDemandMva / s.capacityMva) * 100);
  });

  barWidth(): number { return Math.min(this.utilisation() ?? 0, 100); }

  loadBand(): 'good' | 'mid' | 'high' | 'over' {
    const u = this.utilisation() ?? 0;
    if (u > 100) return 'over';
    if (u >= 90) return 'high';
    if (u >= 70) return 'mid';
    return 'good';
  }

  headroomNote(): string {
    switch (this.loadBand()) {
      case 'over': return this.i18n.t('running over its rated capacity');
      case 'high': return this.i18n.t('heavily loaded, little spare capacity');
      case 'mid':  return this.i18n.t('moderately loaded');
      default:     return this.i18n.t('comfortable spare capacity');
    }
  }

  fmtMva(v: number | undefined | null): string {
    return v == null ? '—' : `${+v.toFixed(v < 10 ? 1 : 0)} MVA`;
  }
}
