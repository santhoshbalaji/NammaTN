import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideBookmark, LucideBookmarkCheck, LucideLandmark, LucideMapPin, LucideMessageCircle } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { MetaService } from '../../core/meta/meta.service';
import { wardPlaceMeta, wardPlaceName } from '../../core/meta/page-meta';
import type { SavedWard, VillagePanchayat, WardPlace, WardRow } from '../../core/wards/ward.models';
import { WardService } from '../../core/wards/ward.service';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { BreadcrumbComponent, type Crumb } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { displayCase } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { whatsappUrl } from '../visit/visit-format';
import { WardLocateComponent } from './ward-locate.component';
import { daysLeft, longDate, partyName, placeAnswer, reservedFor, townOfficer } from './ward-text';
import { injectWardI18n } from './wards.i18n';

/** `/my-ward/:slug` — one town or panchayat union: who is in charge, and the councillor of each ward or the officer of each village. */
@Component({
  selector: 'app-ward-place',
  imports: [
    RouterLink, AsyncComponent, SourceNoteComponent, DataTableComponent, DataTableCellDirective, BreadcrumbComponent, DetailPageComponent, ListCardComponent, NoticeComponent,
    PageHeaderComponent, PanelComponent, SelectDirective, WardLocateComponent, HlmBadge, HlmButton, HlmCard,
    LucideBookmark, LucideBookmarkCheck, LucideLandmark, LucideMapPin, LucideMessageCircle,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Who runs my ward now?')">
      <ui-breadcrumb [items]="crumbs()" />
      <ui-async class="dt-content" [state]="state()" skeleton="cards" [skeletonRows]="4" [emptyText]="i18n.t('We have no town or panchayat union at this address.')" (retry)="load(slug)">
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/my-ward">{{ i18n.t('Find your place') }}</a>
        @if (place(); as p) {
          <ui-page-header class="dt-head" [title]="name()" [subtitle]="i18n.lang() === 'ta' ? '' : p.nameLocal">
            <p meta class="dt-meta">
              <span><svg lucideMapPin aria-hidden="true"></svg><a [routerLink]="['/districts', p.districtSlug]">{{ i18n.tf('{name} district', { name: i18n.pick(p.district, p.districtLocal) }) }}</a></span>
              <span><svg lucideLandmark aria-hidden="true"></svg>{{ size() }}</span>
            </p>
            <a actions hlmBtn variant="outline" size="sm" class="dt-link" [href]="share()" target="_blank" rel="noopener noreferrer">
              <svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}
            </a>
            <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report">{{ i18n.t('Report an issue') }}</a>
          </ui-page-header>

          <div class="dt-body">
            <div class="dt-main">
              <section hlmCard class="lead" aria-labelledby="lead-q">
                <h2 id="lead-q">{{ i18n.t('Who is in charge now?') }}</h2>
                <p class="answer">{{ answer()?.who }}</p>
                @if (p.until && p.charge !== 'ended') {
                  <p class="until">{{ i18n.tf('Until {date}.', { date: date(p.until) }) }} <strong>{{ left(p.until) }}</strong></p>
                }
                <p>{{ answer()?.text }}</p>
                @if (p.kind !== 'panchayat_union') {
                  <dl>
                    @if (p.officer; as o) { <div><dt>{{ officerTitle() }}</dt><dd>{{ o.name }} <small>{{ i18n.tf('on the official list, {date}', { date: date(o.checkedOn) }) }}</small></dd></div> }
                    @if (p.email) { <div><dt>{{ i18n.tf('{officer}’s office', { officer: officerTitle() }) }}</dt><dd><a [href]="'mailto:' + p.email">{{ p.email }}</a></dd></div> }
                    @if (p.site) { <div><dt>{{ i18n.t('Official website') }}</dt><dd><a [href]="p.site" target="_blank" rel="noopener noreferrer">{{ siteName() }}</a></dd></div> }
                  </dl>
                }
              </section>

              @if (p.wards?.length) {
                <section hlmCard class="lead" aria-labelledby="ward-q">
                  <h2 id="ward-q">{{ i18n.t('Your ward') }}</h2>
                  <div class="pick">
                    <label for="ward-no">{{ i18n.t('Ward') }}</label>
                    <select hlmSelect id="ward-no" (change)="choose({ ward: $any($event.target).value })">
                      <option value="">{{ i18n.t('Choose your ward') }}</option>
                      @for (w of p.wards; track w.no) { <option [value]="w.no" [selected]="w.no === ward()?.no">{{ w.no }}{{ w.name ? ' · ' + w.name : '' }}</option> }
                    </select>
                    <app-ward-locate variant="outline" />
                  </div>
                  <div aria-live="polite">
                    @if (ward(); as w) {
                      <p class="answer">{{ w.name || i18n.t('No councillor was elected here in 2022') }}</p>
                      <dl>
                        @if (w.name) {
                          <div><dt>{{ i18n.t('Post') }}</dt><dd>{{ i18n.tf(p.charge === 'council' ? 'Councillor of ward {n}' : 'Councillor of ward {n} until {date}', { n: w.no, date: date(p.until) }) }}</dd></div>
                          <div><dt>{{ i18n.t('Party when elected') }}</dt><dd>{{ party(w.party) }}</dd></div>
                        }
                        <div><dt>{{ i18n.t('Reserved for') }}</dt><dd>{{ reserved(w.reservation) }}</dd></div>
                        @if (w.zone) { <div><dt>{{ i18n.t('Zone') }}</dt><dd>{{ zone(w.zone) }}</dd></div> }
                        @if (seat(); as s) { <div><dt>{{ i18n.t('MLA') }}</dt><dd><a [routerLink]="['/assemblies', s.slug]">{{ s.mla || i18n.t('Vacant') }}</a> ({{ i18n.pick(s.name, s.nameLocal) }})</dd></div> }
                        @if (w.open) { <div><dt>{{ i18n.t('Citizen reports open') }}</dt><dd>{{ w.open }}</dd></div> }
                      </dl>
                      <button hlmBtn [variant]="kept() ? 'secondary' : 'outline'" size="sm" type="button" [attr.aria-pressed]="kept()" (click)="keep()">
                        @if (kept()) { <svg lucideBookmarkCheck class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Saved as my ward') }} } @else { <svg lucideBookmark class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Save as my ward') }} }
                      </button>
                    } @else if (here()) {
                      <ui-notice tone="muted">{{ i18n.t('You are in this town, but the map does not show which ward. Your property tax receipt usually shows the ward number.') }}</ui-notice>
                    } @else {
                      <p>{{ i18n.t('Your property tax receipt usually shows the ward number.') }}</p>
                    }
                  </div>
                </section>

                <ui-panel [title]="i18n.t('Councillors by ward')" [level]="2" [description]="i18n.t('Elected in February 2022, with later by-elections. Names are in Tamil, as the State Election Commission printed them.')">
                  <ui-data-table [columns]="columns()" [rows]="p.wards!" [rowKey]="byNo" [caption]="i18n.t('Councillors by ward')" [pageSizes]="[25, 50, 100]">
                    <ng-template uiCell="no" let-row><a [routerLink]="[]" scroll="manual" [queryParams]="{ ward: row.no }" (click)="top()">{{ row.no }}</a></ng-template>
                  </ui-data-table>
                </ui-panel>
              }

              @if (p.panchayats?.length) {
                <section hlmCard class="lead" aria-labelledby="ward-q">
                  <h2 id="ward-q">{{ i18n.t('Your village panchayat') }}</h2>
                  <div class="pick">
                    <label for="village">{{ i18n.t('Village panchayat') }}</label>
                    <select hlmSelect id="village" (change)="choose({ village: $any($event.target).value })">
                      <option value="">{{ i18n.t('Choose your village panchayat') }}</option>
                      @for (v of p.panchayats; track v.name) { <option [value]="v.lgd ?? v.name" [selected]="v === village()">{{ v.name }}</option> }
                    </select>
                    <app-ward-locate variant="outline" />
                  </div>
                  <div aria-live="polite">
                    @if (village(); as v) {
                      <p class="answer">{{ v.isNew ? i18n.t('Block Development Officer (Village Panchayats)') : i18n.t('Zonal Deputy Block Development Officer') }}</p>
                      <p class="until">
                        @if (villageOver()) { {{ i18n.tf('The order ran until {until}. We have not found a newer order yet.', { until: date(villageUntil()) }) }} }
                        @else { {{ i18n.tf('Special Officer of {village} until {date}.', { village: v.name, date: date(villageUntil()) }) }} <strong>{{ left(villageUntil()) }}</strong> }
                      </p>
                      <p>{{ i18n.tf(v.isNew ? 'This village panchayat was formed in July 2026. There is no elected president now. Ask at the {union} block office.' : 'There is no elected president now. Ask at the {union} block office.', { union: i18n.pick(p.name, p.nameLocal) }) }}</p>
                      <button hlmBtn [variant]="kept() ? 'secondary' : 'outline'" size="sm" type="button" [attr.aria-pressed]="kept()" (click)="keep()">
                        @if (kept()) { <svg lucideBookmarkCheck class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Saved as my village') }} } @else { <svg lucideBookmark class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Save as my village') }} }
                      </button>
                    } @else {
                      <p>{{ i18n.t('Each village panchayat is run by the Deputy Block Development Officer of its zone.') }}</p>
                    }
                  </div>
                </section>

                <ui-panel [title]="i18n.t('Village panchayats')" [count]="p.panchayats!.length" [level]="2">
                  <ul class="villages">
                    @for (v of p.panchayats; track v.name) {
                      <li><a [routerLink]="[]" scroll="manual" [queryParams]="{ village: v.lgd ?? v.name }" (click)="top()">{{ v.name }}</a>@if (v.isNew) { <span hlmBadge variant="civic">{{ i18n.t('New') }}</span> }</li>
                    }
                  </ul>
                  @if (p.newUnions?.length) {
                    <p class="note">{{ i18n.tf('New unions formed in this district in July 2026: {names}. The official map does not show them yet, so their villages are still listed under the old unions.', { names: p.newUnions!.join(', ') }) }}</p>
                  }
                </ui-panel>
              }
            </div>

            <aside class="dt-rail">
              <ui-panel [title]="i18n.t('What comes next')" [level]="2">
                <ul class="lines">
                  @if (p.kind === 'panchayat_union') {
                    <li>{{ i18n.t('Officers stay in charge until the order ends or new members are elected, whichever is first.') }}</li>
                    <li>{{ i18n.t('No date for village elections has been announced.') }}</li>
                  } @else {
                    @if (p.wards?.length) { <li>{{ i18n.tf('Councillors elected in 2022 hold office until {date}.', { date: date(p.until) }) }}</li> }
                    <li>{{ i18n.t('No date for the next town elections has been announced.') }}</li>
                    <li>{{ i18n.t('Without a council, the Government can appoint an officer for up to six months, or until new councillors take office.') }}</li>
                  }
                </ul>
              </ui-panel>
              @if (p.assemblies.length) {
                <ui-panel [title]="i18n.t(p.assemblies.length > 1 ? 'MLAs for this area' : 'MLA for this area')" [level]="2">
                  <ul class="dt-list">
                    @for (a of seats(); track a.slug) {
                      <li><ui-list-card dense chevron [title]="a.mla || i18n.t('Vacant')" [link]="['/assemblies', a.slug]" [level]="3">
                        <ng-container meta><span>{{ i18n.pick(a.name, a.nameLocal) }}</span>@if (a.party) { <span>{{ a.party }}</span> }</ng-container>
                      </ui-list-card></li>
                    }
                  </ul>
                  @if (p.assemblies.length > seats().length) {
                    <button hlmBtn variant="link" size="sm" type="button" (click)="allSeats.set(true)">{{ i18n.tf('Show all {n}', { n: p.assemblies.length }) }}</button>
                  }
                </ui-panel>
              }
              <ui-panel [title]="i18n.t('Where this comes from')" [level]="2">
                <ui-source-note compact [asOf]="p.checkedOn" [asOfLabel]="i18n.t('Checked on')" [sources]="sources()"
                  [coverage]="i18n.t('NammaTN is independent of the Government. If something is wrong or out of date, tell us.')" />
                <a hlmBtn variant="link" size="sm" class="self-start" routerLink="/feedback">{{ i18n.t('Report a mistake') }}</a>
              </ui-panel>
            </aside>
          </div>
        }
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    :host { display: block; }
    /* Unlayered: beats the helm card recipe. */
    .lead { display: flex; flex-direction: column; gap: var(--ds-space-xs); padding: var(--ds-space-md) var(--ds-space-lg); border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs); overflow: visible; scroll-margin-top: 4.5rem; }
    @media (max-width: 560px) { .lead { padding: var(--ds-space-md); } }
    .lead h2 { margin: 0; font-size: var(--ds-text-label); font-weight: var(--ds-text-label-weight); color: var(--text-secondary); }
    .lead p { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lead > div[aria-live] { display: flex; flex-direction: column; align-items: flex-start; gap: var(--ds-space-xs); }
    .lead ui-notice { width: 100%; }
    .lead .answer { font-size: var(--ds-text-section-title); font-weight: 700; line-height: 1.35; color: var(--text-primary); }
    .lead .until { color: var(--text-primary); }
    .until strong { color: var(--text-brand); }
    dl { margin: 0; display: grid; gap: 0.3rem; width: 100%; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); }
    dl div { display: grid; grid-template-columns: minmax(0, min(38%, 11rem)) minmax(0, 1fr); gap: var(--ds-space-sm); }
    dt { color: var(--text-secondary); }
    dd { margin: 0; color: var(--text-primary); overflow-wrap: anywhere; }
    dd small { font-size: var(--ds-text-tagline); color: var(--text-muted); }
    .pick { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); }
    .pick label { font-weight: var(--ds-text-label-weight); }
    .pick select { width: auto; flex: 0 1 22rem; min-width: 12rem; }
    .villages { list-style: none; margin: 0; padding: 0; columns: 9.5rem auto; column-gap: var(--ds-space-md); font-size: var(--ds-text-meta); }
    .villages li { break-inside: avoid; padding: 0.3rem 0; display: flex; align-items: center; gap: var(--ds-space-2xs); overflow-wrap: anywhere; }
    .note { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .lines { margin: 0; padding-left: 1.1rem; list-style: disc; display: grid; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    a:not([hlmBtn]) { color: var(--text-brand); }
    .dt-meta a { color: inherit; }
  `],
})
export class WardPlaceComponent implements OnInit {
  private readonly wards = inject(WardService);
  private readonly meta = inject(MetaService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectWardI18n();
  readonly byNo = (w: WardRow) => w.no;

  slug = '';
  readonly state = signal<AsyncState>('loading');
  readonly place = signal<WardPlace | null>(null);
  readonly allSeats = signal(false);
  private readonly params = toSignal(this.route.queryParamMap, { requireSync: true });

  readonly ward = computed(() => this.place()?.wards?.find((w) => String(w.no) === this.params().get('ward')) ?? null);
  readonly village = computed<VillagePanchayat | null>(() => {
    const v = this.params().get('village');
    return (v && this.place()?.panchayats?.find((x) => String(x.lgd) === v || x.name === v)) || null;
  });
  /** Located in this town, but its ward is not known. */
  readonly here = computed(() => this.params().has('here'));

  readonly name = computed(() => { const p = this.place(); return p ? wardPlaceName(p, this.i18n) : ''; });
  readonly answer = computed(() => { const p = this.place(); return p ? placeAnswer(p, this.i18n) : null; });
  readonly officerTitle = computed(() => townOfficer(this.place()?.kind ?? 'municipality', this.i18n));
  readonly siteName = computed(() => this.place()?.site?.replace(/^https?:\/\/(www\.)?/, '').replace(/\/$/, '') ?? '');
  readonly seat = computed(() => this.place()?.assemblies.find((a) => a.slug === this.ward()?.assembly) ?? null);
  readonly seats = computed(() => { const all = this.place()?.assemblies ?? []; return this.allSeats() ? all : all.slice(0, 5); });

  readonly size = computed(() => {
    const p = this.place();
    if (!p) return '';
    if (p.panchayats) return this.i18n.tf('{n} village panchayats', { n: p.panchayats.length });
    return p.wards?.length ? this.i18n.tf('{n} wards', { n: p.wards.length }) : this.i18n.t('No wards yet');
  });

  readonly villageUntil = computed(() => { const p = this.place(); return (this.village()?.isNew ? p?.newUntil : p?.until) ?? ''; });
  readonly villageOver = computed(() => (this.place()?.today ?? '') > this.villageUntil());

  readonly columns = computed<DataTableColumn<WardRow>[]>(() => {
    const rows = this.place()?.wards ?? [];
    const seats = new Map(this.place()?.assemblies.map((a) => [a.slug, this.i18n.pick(a.name, a.nameLocal)]));
    const cols: DataTableColumn<WardRow>[] = [
      { key: 'no', header: this.i18n.t('Ward'), sortable: true },
      { key: 'name', header: this.i18n.t('Councillor'), value: (w) => w.name || '—' },
      { key: 'party', header: this.i18n.t('Party'), sortable: true, value: (w) => this.party(w.party) },
      { key: 'reservation', header: this.i18n.t('Reserved for'), value: (w) => this.reserved(w.reservation) },
    ];
    if (rows.some((w) => w.zone)) cols.push({ key: 'zone', header: this.i18n.t('Zone'), sortable: true, value: (w) => this.zone(w.zone ?? '') });
    if (seats.size > 1 && rows.some((w) => w.assembly)) cols.push({ key: 'assembly', header: this.i18n.t('Assembly seat'), sortable: true, value: (w) => seats.get(w.assembly ?? '') ?? '' });
    return cols;
  });

  readonly crumbs = computed<Crumb[]>(() => [{ label: this.i18n.t('Who runs my ward now?'), link: '/my-ward' }, ...(this.place() ? [{ label: this.name() }] : [])]);

  readonly sources = computed<SourceLink[]>(() => {
    const p = this.place();
    if (!p) return [];
    const out: SourceLink[] = [];
    if (p.resultsUrl && p.wards) out.push({ label: this.i18n.t('State Election Commission results, 2022'), href: p.resultsUrl });
    if (p.officer) out.push({ label: this.i18n.t('Town panchayat officers, Directorate of Town Panchayats'), href: p.officer.sourceUrl });
    if (p.actUrl) out.push({ label: this.i18n.t('Urban Local Bodies Act, 1998'), href: p.actUrl });
    for (const o of [p.order, p.newOrder]) if (o) out.push({ label: `${o.number}, ${longDate(o.date, this.i18n)}`, href: o.url });
    return out;
  });

  /** The chosen ward or village as the reader keeps it. */
  private readonly mine = computed<SavedWard | null>(() => {
    const p = this.place();
    const w = this.ward();
    const v = this.village();
    if (!p || (!w && !v)) return null;
    const base = { slug: p.slug, name: p.name, nameLocal: p.nameLocal, kind: p.kind };
    return w ? { ...base, ward: w.no } : { ...base, village: String(v!.lgd ?? v!.name), villageName: v!.name };
  });
  readonly kept = computed(() => {
    const a = this.mine();
    const b = this.wards.saved();
    return !!a && !!b && a.slug === b.slug && a.ward === b.ward && a.village === b.village;
  });

  readonly share = computed(() => {
    const p = this.place();
    if (!p) return '';
    const w = this.ward();
    const v = this.village();
    const line = w?.name
      ? this.i18n.tf('Ward {n} councillor: {name} ({party})', { n: w.no, name: w.name, party: this.party(w.party) })
      : v ? `${v.name}: ${this.i18n.t(v.isNew ? 'Block Development Officer (Village Panchayats)' : 'Zonal Deputy Block Development Officer')}` : (this.answer()?.who ?? '');
    const until = p.until && p.charge !== 'ended' ? this.i18n.tf('In charge until {date}.', { date: this.date(v ? this.villageUntil() : p.until) }) : '';
    const query = w ? `?ward=${w.no}` : v ? `?village=${encodeURIComponent(v.lgd ?? v.name)}` : '';
    return whatsappUrl([`${this.i18n.t('Who is in charge now?')} ${this.name()}`, line, until], `/my-ward/${p.slug}${query}`, this.i18n.lang());
  });

  ngOnInit(): void {
    this.route.paramMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((p) => this.load(p.get('slug') ?? ''));
  }

  load(slug: string): void {
    this.slug = slug;
    this.place.set(null);
    this.allSeats.set(false);
    this.state.set('loading');
    this.wards.place(slug).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (p) => {
        if (slug !== this.slug) return;
        this.place.set(p);
        this.state.set('ready');
        this.meta.set(wardPlaceMeta(p, this.i18n));
      },
      error: (e: { status?: number }) => {
        if (slug !== this.slug) return;
        const missing = e.status === 404;
        this.state.set(missing ? 'empty' : 'error');
        if (missing) this.meta.noindex();
      },
    });
  }

  choose(to: { ward?: string; village?: string }): void {
    void this.router.navigate([], { relativeTo: this.route, queryParams: { ward: to.ward || null, village: to.village || null }, replaceUrl: true, scroll: 'manual' });
  }

  keep(): void { this.wards.save(this.kept() ? null : this.mine()); }

  /** A row was picked: its answer is in the card above. */
  top(): void { document.getElementById('ward-q')?.scrollIntoView({ block: 'center', behavior: 'smooth' }); }

  date(day: string | undefined): string { return longDate(day, this.i18n); }
  left(day: string | undefined): string { return daysLeft(this.place()?.today ?? '', day, this.i18n); }
  party(code: string): string { return partyName(code, this.i18n); }
  reserved(code: string | undefined): string { return reservedFor(code, this.i18n); }
  zone(z: string): string { return displayCase(z); }
}
