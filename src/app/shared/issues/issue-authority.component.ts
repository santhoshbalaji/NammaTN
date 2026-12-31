import { ChangeDetectionStrategy, Component, computed, input, output, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucideBuilding2, LucideChevronDown, LucideLandmark, LucideMapPin, LucideUser } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { IssueDetail } from '../../core/issues/issue.models';
import { PublicAssemblyRow, PublicMinisterRow } from '../../core/public-dashboards/public-dashboard.models';
import { XRecipient } from '../../core/social/social.service';
import { NoticeComponent } from '../../ui/notice.component';
import { PanelComponent } from '../../ui/panel.component';
import { RecordRowComponent } from '../../ui/record-row.component';
import { LiveSourceComponent } from '../live-contacts/live-contacts.component';
import { injectIssueI18n } from './issue-report.i18n';
import { XHandleChipsComponent } from './x-handle-chips.component';

let nextId = 0;

interface MinisterRow { name: string; position?: string; slug?: string; x: XRecipient[] }

/** Local-body name without generic words, so "Chennai" matches "Greater Chennai Corporation". */
function localBodyKey(name: string): string {
  return name.toLowerCase()
    .replace(/\b(greater|city|municipal|corporation|municipality|town|panchayat|council|the|of)\b/g, '')
    .replace(/[^a-z0-9]/g, '');
}

const personKey = (name = '') => name.toLowerCase().replace(/\b(thiru|tmt|selvi|dr|mr|mrs|ms)\b/g, '').replace(/[^a-z]/g, '');

/**
 * "Relevant public authority" of a report: every office and person once, with
 * everything known about them on their own row (role, party, seat, X account,
 * public record). Opens with the note that nothing was sent to them and closes
 * with what the record links mean. On phones the elected representatives fold
 * under their names.
 *
 *   <app-issue-authority [issue]="i" [x]="xAuthorities()" [collector]="collectorName()"
 *     [assembly]="assemblyRecord()" [ministers]="portfolioMinisters()" (tag)="…">
 *     <div reassign>…Change classification…</div>
 *   </app-issue-authority>
 */
@Component({
  selector: 'app-issue-authority',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [RouterLink, LucideArrowUpRight, LucideBuilding2, LucideChevronDown, LucideLandmark, LucideMapPin, LucideUser, HlmButton, NoticeComponent, PanelComponent, RecordRowComponent, LiveSourceComponent, XHandleChipsComponent],
  template: `
    @let i = issue();
    <ui-panel [title]="i18n.t('Relevant public authority')" [level]="level()">
      <ui-notice class="ia-notice">{{ i18n.t('This is a NammaTN classification for public reference. This report was not sent to or acknowledged by the department, Minister, MLA or their offices.') }}</ui-notice>

      <div class="ia-grid" [class.ia-grid--one]="!hasReps()">
        <div class="ia-col ia-dept">
          <p class="ia-h" [id]="uid + '-d'">{{ i18n.t('Department and district') }}</p>
          @if (i.routedTo; as r) {
            <ul [attr.aria-labelledby]="uid + '-d'">
              <li ui-record-row [kind]="i18n.t('Department')">
                <svg mark lucideLandmark aria-hidden="true"></svg>
                <ng-container name>
                  @if (r.departmentSlug) { <a [routerLink]="['/departments', r.departmentSlug]">{{ deptName() }}</a> } @else { {{ deptName() }} }
                </ng-container>
                @if (i.wingName) {
                  <p>{{ i18n.t('Specialised wing') }}: <strong>{{ i.wingName }}</strong>@if (i.wingHelpline) { · <a class="ia-tel" [href]="'tel:' + i.wingHelpline">{{ i.wingHelpline }}</a> }</p>
                }
                @if (r.localBodyName) {
                  <p>{{ i18n.t('Local authority') }}: <strong>{{ r.localBodyName }}</strong>@if (i.wardName) { ({{ i18n.pick(i.wardName, i.wardNameLocal) }}) }</p>
                }
                @if (r.responsibleName || r.responsibleLabel) {
                  <p>{{ i18n.t('Responsible official') }}: <strong>{{ r.responsibleName || r.responsibleLabel }}</strong>@if (r.responsibleName && r.responsibleLabel) { · {{ r.responsibleLabel }} }</p>
                }
                @if (r.deliveryAgencyName) {
                  <p>{{ i18n.t('Service agency') }}: <strong>{{ r.deliveryAgencyAbbr || r.deliveryAgencyName }}</strong>@if (r.deliveryAgencyHelpline) { · <a class="ia-tel" [href]="'tel:' + r.deliveryAgencyHelpline">{{ r.deliveryAgencyHelpline }}</a> }</p>
                }
                @if (!r.officeName) { <p>{{ i18n.t('Specific office for this district is not yet on record.') }}</p> }
                <ng-container links>
                  <app-x-handles [items]="institutions().dept" /><app-x-handles [items]="institutions().local" />
                  @if (records() && deptSlug()) {
                    <a class="ia-go" [routerLink]="['/departments', deptSlug(), 'dashboard']" [attr.aria-label]="i18n.t('Open record') + ': ' + deptName()">{{ i18n.t('Open record') }}<svg lucideArrowUpRight aria-hidden="true"></svg></a>
                  }
                </ng-container>
              </li>
              @if (r.officeName) {
                <li ui-record-row [kind]="collector() ? r.officeName : i18n.t('District office')">
                  <svg mark lucideBuilding2 aria-hidden="true"></svg>
                  <ng-container name>{{ collector() || r.officeName }}</ng-container>
                  @if (collector()) { <p>{{ i18n.t('District Collector') }}</p> }
                  @if (r.officeAddress) { <p>{{ r.officeAddress }}</p> }
                  @if (r.officeContactUrl) { <app-live-source [href]="r.officeContactUrl" /> }
                  <ng-container links><app-x-handles [items]="xOf('district')" /></ng-container>
                </li>
              } @else if (xOf('district').length) {
                <li ui-record-row [kind]="i18n.t('District administration')">
                  <svg mark lucideBuilding2 aria-hidden="true"></svg>
                  <ng-container name>{{ xOf('district')[0].label }}</ng-container>
                  <ng-container links><app-x-handles [items]="xOf('district')" /></ng-container>
                </li>
              }
            </ul>
          } @else {
            <p class="ia-muted">{{ i18n.t('Classification pending.') }}</p>
          }
          <ng-content select="[reassign]" />
        </div>

        @if (hasReps()) {
          <div class="ia-col ia-reps">
            <div class="ia-colhead">
              <p class="ia-h ia-wide" [id]="uid + '-r'">{{ i18n.t('Elected representatives') }}</p>
              <button hlmBtn variant="ghost" type="button" class="ia-fold" [attr.aria-expanded]="repsOpen()" [attr.aria-controls]="uid + '-reps'" (click)="repsOpen.set(!repsOpen())">
                <span>{{ i18n.t('Elected representatives') }}<small>{{ repNames() }}</small></span>
                <svg lucideChevronDown aria-hidden="true"></svg>
              </button>
              @if (i.acId) {
                <a class="ia-go" [routerLink]="['/issues']" [queryParams]="{ acId: i.acId, context: i.acName || 'My constituency' }">{{ i18n.t('All issues in') }} {{ i.acName || i18n.t('this constituency') }}<svg lucideArrowUpRight aria-hidden="true"></svg></a>
              }
            </div>
            <ul [id]="uid + '-reps'" [class.ia-folded]="!repsOpen()" [attr.aria-label]="i18n.t('Elected representatives')">
              @if (i.mlaName || assembly()) {
                <li ui-record-row [kind]="i.mlaName ? 'MLA' : i18n.t('Assembly constituency')">
                  <ng-container mark>
                    @if (i.mlaPhotoUrl) { <img [src]="i.mlaPhotoUrl" [alt]="i.mlaName" loading="lazy" decoding="async" width="40" height="40" /> }
                    @else if (i.mlaName) { <svg lucideUser aria-hidden="true"></svg> } @else { <svg lucideMapPin aria-hidden="true"></svg> }
                  </ng-container>
                  <ng-container name>
                    @if (i.mlaName) { {{ i.mlaName }}@if (i.mlaParty) { <small> · {{ i.mlaParty }}</small> } } @else { {{ acLabel() }} }
                  </ng-container>
                  @if (i.mlaName && acLabel()) { <p>{{ i18n.t('Assembly constituency') }}: <strong>{{ acLabel() }}</strong></p> }
                  <ng-container links>
                    <app-x-handles [items]="xOf('mla')" />
                    @if (assembly(); as a) {
                      <a class="ia-go" [routerLink]="['/assemblies', a.slug]" [attr.aria-label]="i18n.t('Open record') + ': ' + acLabel()">{{ i18n.t('Open record') }}<svg lucideArrowUpRight aria-hidden="true"></svg></a>
                    }
                  </ng-container>
                </li>
              }
              @if (i.mpName) {
                <li ui-record-row kind="MP">
                  <svg mark lucideUser aria-hidden="true"></svg>
                  <ng-container name>{{ i.mpName }}@if (i.mpParty) { <small> · {{ i.mpParty }}</small> }</ng-container>
                </li>
              }
              @for (m of ministerRows(); track m.name) {
                <li ui-record-row [kind]="i18n.t('Minister')">
                  <svg mark lucideUser aria-hidden="true"></svg>
                  <ng-container name>{{ m.name }}</ng-container>
                  @if (m.position) { <p>{{ i18n.t(m.position) }}</p> }
                  <ng-container links>
                    <app-x-handles [items]="m.x" />
                    @if (m.slug) {
                      <a class="ia-go" [routerLink]="['/government/ministers', m.slug]" [attr.aria-label]="i18n.t('Open record') + ': ' + m.name">{{ i18n.t('Open record') }}<svg lucideArrowUpRight aria-hidden="true"></svg></a>
                    }
                  </ng-container>
                </li>
              }
              @for (x of xOf('cm_office'); track x.handle) {
                <li ui-record-row kind="CMO">
                  <svg mark lucideLandmark aria-hidden="true"></svg>
                  <ng-container name>{{ x.label }}</ng-container>
                  <ng-container links><app-x-handles [items]="[x]" /></ng-container>
                </li>
              }
            </ul>
            @if (loading()) { <p class="ia-muted" role="status">{{ i18n.t('Finding related public records…') }}</p> }
          </div>
        }

        @if (x().length) {
          <div class="ia-tag">
            <p>{{ i18n.t('X accounts shown are verified from official sources.') }}</p>
            @if (canTag()) {
              <button hlmBtn variant="outline" type="button" (click)="tag.emit()"><span class="ia-x" aria-hidden="true">𝕏</span>{{ i18n.t('Tag them on X') }}</button>
            }
          </div>
        }
      </div>

      @if (records() && (i.acId || deptSlug())) {
        <p class="ia-foot">
          <strong>{{ i18n.t('Classification only') }}.</strong>
          {{ i18n.t('These links show public records associated with this report’s location and department. They do not mean an MLA, Minister or department received, acknowledged or acted on the report.') }}
        </p>
      }
    </ui-panel>
  `,
  styles: [`
    :host { display: block; min-width: 0; container-type: inline-size; }
    p, ul { margin: 0; padding: 0; }
    ul { list-style: none; }
    .ia-notice { --nt-size: var(--ds-text-label); }
    .ia-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--ds-space-md); margin-top: var(--ds-space-2xs); }
    .ia-col { min-width: 0; }
    .ia-h { font-size: var(--ds-text-label); font-weight: 700; line-height: 1.4; color: var(--text-secondary); }
    .ia-wide { display: none; }
    .ia-muted { font-size: var(--ds-text-label); color: var(--text-secondary); }
    .ia-tel, .ia-go { color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .ia-tel:hover, .ia-go:hover { text-decoration: underline; }
    .ia-go { display: inline-flex; align-items: center; gap: 0.2rem; min-height: 2.75rem; font-size: var(--ds-text-meta); }
    .ia-go svg { width: 0.875rem; height: 0.875rem; flex-shrink: 0; }
    .ia-go:focus-visible, .ia-tel:focus-visible { outline: 2px solid var(--border-focus); outline-offset: 2px; border-radius: var(--ds-radius-sm); }
    .ia-fold {
      display: flex; justify-content: space-between; width: 100%; height: auto; min-height: 3.25rem; gap: var(--ds-space-sm);
      padding: var(--ds-space-xs) 0; border: 0; border-top: 1px solid var(--border-default); border-radius: 0;
      font-size: var(--ds-text-body); font-weight: 650; text-align: left; white-space: normal; color: var(--text-primary);
    }
    .ia-fold small { display: block; font-size: var(--ds-text-meta); font-weight: 500; line-height: 1.45; color: var(--text-secondary); }
    .ia-fold svg { width: 1rem; height: 1rem; transition: transform var(--duration-fast); }
    .ia-fold[aria-expanded='true'] svg { transform: rotate(180deg); }
    .ia-folded { display: none; }
    .ia-tag {
      display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--ds-space-xs) var(--ds-space-md);
      padding: var(--ds-space-xs) var(--ds-space-md); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-muted);
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    .ia-tag [hlmBtn] { max-width: 100%; height: auto; min-height: 2.75rem; white-space: normal; }
    .ia-x { font-weight: 800; }
    .ia-foot { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-soft); font-size: var(--ds-text-meta); line-height: 1.5; color: var(--text-secondary); }
    .ia-foot strong { font-weight: 600; color: var(--text-primary); }

    /* Two columns: offices left, representatives right (always open). */
    @container (min-width: 44rem) {
      .ia-grid:not(.ia-grid--one) { grid-template: 'd r' auto 't r' 1fr / minmax(0, 1fr) minmax(0, 1fr); gap: var(--ds-space-xs) var(--ds-space-2xl); }
      .ia-grid:not(.ia-grid--one) .ia-dept { grid-area: d; }
      .ia-reps { grid-area: r; }
      .ia-grid:not(.ia-grid--one) .ia-tag { grid-area: t; align-self: end; }
      .ia-colhead { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 0 var(--ds-space-sm); }
      .ia-wide { display: block; }
      .ia-fold { display: none; }
      .ia-folded { display: block; }
      .ia-go { min-height: 0; }
      .ia-tag [hlmBtn] { min-height: 2.25rem; }
    }
  `],
})
export class IssueAuthorityComponent {
  protected readonly i18n = injectIssueI18n();

  readonly issue = input.required<IssueDetail>();
  /** Heading element: 2 on the public page, 3 inside a staff portal. */
  readonly level = input<2 | 3>(2);
  /** Verified official X accounts for this report (from the X tracker). */
  readonly x = input<XRecipient[]>([]);
  /** The District Collector's name when the routed office is the collectorate. */
  readonly collector = input('');
  readonly assembly = input<PublicAssemblyRow | null>(null);
  readonly ministers = input<PublicMinisterRow[]>([]);
  readonly loading = input(false);
  /** Link the public records (off inside the staff portals). */
  readonly records = input(true);
  readonly canTag = input(false);
  readonly tag = output<void>();

  protected readonly uid = `ia-${nextId++}`;
  readonly repsOpen = signal(false);

  readonly deptSlug = computed(() => this.issue().routedTo?.departmentSlug || this.issue().departmentSlug || '');
  readonly deptName = computed(() => {
    const i = this.issue();
    return i.routedTo?.departmentName || i.departmentName || i.categoryName || this.i18n.t('Relevant department');
  });
  readonly acLabel = computed(() => {
    const a = this.assembly();
    return a ? `AC ${a.acNumber} ${this.i18n.pick(a.name, a.nameLocal)}` : this.issue().acName ?? '';
  });

  xOf(role: string): XRecipient[] { return this.x().filter((x) => x.role === role); }

  /** The local body's own account sits with it, the rest with the department. */
  readonly institutions = computed(() => {
    const inst = this.xOf('institution');
    const lb = localBodyKey(this.issue().routedTo?.localBodyName ?? '');
    const isLocal = (x: XRecipient) => {
      const k = localBodyKey(x.label);
      return !!lb && !!k && (k === lb || (lb.length >= 4 && k.includes(lb)) || (k.length >= 4 && lb.includes(k)));
    };
    return { local: inst.filter(isLocal), dept: inst.filter((x) => !isLocal(x)) };
  });

  /** Portfolio Ministers joined to their X accounts by name; an account without a match keeps its own row. */
  readonly ministerRows = computed<MinisterRow[]>(() => {
    const accounts = this.xOf('minister');
    const used = new Set<XRecipient>();
    const rows: MinisterRow[] = this.ministers().map((m) => {
      const mine = accounts.filter((x) => personKey(x.label) === personKey(m.name));
      mine.forEach((x) => used.add(x));
      return { name: m.name, position: m.position, slug: m.slug, x: mine };
    });
    return [...rows, ...accounts.filter((x) => !used.has(x)).map((x) => ({ name: x.label, x: [x] }))];
  });

  readonly hasReps = computed(() => {
    const i = this.issue();
    return !!(i.mlaName || i.mpName || this.assembly() || this.ministerRows().length || this.xOf('cm_office').length);
  });
  /** The names shown on the folded header on phones. */
  readonly repNames = computed(() => {
    const i = this.issue();
    return [i.mlaName, i.mpName, ...this.ministerRows().map((m) => m.name), this.xOf('cm_office').length ? 'CMO' : '']
      .filter(Boolean).join(', ');
  });
}
