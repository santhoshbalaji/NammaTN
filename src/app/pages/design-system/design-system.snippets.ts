/**
 * Usage snippets shown on /design-system. Code, not prose — deliberately not
 * translated. Keep them short and copy-pasteable.
 */
export const SNIPPETS = {
  mapFrame: `<!-- point maps: markers + legend on the shared frame -->
<app-tn-point-map size="fill" flush [points]="pts()" [legend]="legend()"
  [countLabel]="i18n.t('sites on the map')" (pointClick)="open($event)" />

<!-- custom Leaflet maps: own the canvas, the frame owns the chrome -->
<ui-map-frame size="section" [count]="n" [legend]="legend()" [(basemap)]="basemap">
  <div #canvas class="ui-map-canvas" role="img" [attr.aria-label]="…"></div>
  <div uiMapLayers>
    <div class="umap-switch" role="group">
      <button hlmToggle variant="segment" class="umap-btn" …>{{ i18n.t('Rivers') }}</button>
    </div>
  </div>
</ui-map-frame>
// map = createTnMap(el, { homeLabel, onHome: () => fit.goHome() });
// fit = new MapFit(map); fit.setHome(TN_BOUNDS); observeMapSize(map, el, fit);
// tiles = swapBasemap(map, tiles, basemap, theme.isDark());`,
  mapPage: `<ui-map-page [listLabel]="…" [mapLabel]="…">   <!-- [viewport]="false" inside a hub -->
  <ui-page-header class="mp-head" … />
  <div class="mp-kpis"><ui-stat-tile selectable controlled … /></div>
  <ui-filter-chips class="mp-chips" … />
  <div class="mp-filters"><div class="mp-search">…</div><select hlmSelect>…</select></div>
  <p class="mp-count">…</p>
  <ul class="mp-cards"><li><ui-list-card … /></li></ul>
  <ui-pager class="mp-pager" … />
  <ng-container mpMap>@defer (when isBrowser) { <app-x-map flush /> }</ng-container>
  <ui-rank-panel mpRail [title]="i18n.t('Hotspots')" [rows]="rows()" (picked)="focus($event)" />
</ui-map-page>`,
  directoryPage: `<ui-directory-page>                          <!-- inHub: a Government / Tamil Nadu hub tab -->
  <ui-page-header class="dp-head" … />             <!-- hub tab: [level]="2" [bordered]="false", no eyebrow -->
  <ui-notice class="dp-notice" … />                <!-- civic = independent / not official · muted = sources -->
  <div class="dp-kpis"><ui-stat-tile … /></div>    <!-- no icons; tone only for a status -->
  <ui-filter-chips class="dp-chips" controlled … /> <!-- zero counts stay enabled -->
  <div class="dp-applied"><ui-filter-tag … /></div>
  <ui-directory-toolbar class="dp-toolbar" [query]="list.get('q')" (queryChange)="list.setFilters({ q: $event }, { replace: true })" [placeholder]="…">
    <select hlmSelect>…</select>                   <!-- selects right, then Near me / sort -->
  </ui-directory-toolbar>
  <ui-async …>
    <ui-result-count class="dp-count" [start]="v.start" [end]="v.end" [total]="v.total" [noun]="i18n.t('stations')" />
    <ul class="dp-grid" data-grid="places">…</ul>  <!-- places: 3 cols · people: 2 cols -->
    <ui-pager class="dp-pager" … />
  </ui-async>
</ui-directory-page>`,
  dashboardPage: `<ui-dashboard-page>
  <ui-page-header class="db-head" [title]="…" [subtitle]="…" [description]="…">   <!-- NO eyebrow -->
    <ui-source-note meta [asOf]="d.asOf" [sources]="[{ label: 'Citizen Budget', href }]" [coverage]="…" />
    <label actions class="db-context">FY <select hlmSelect>…</select></label>     <!-- 1 context selects -->
    <a actions hlmBtn variant="outline" size="sm" class="db-link">District map</a> <!-- 2 secondary links (≤2) -->
    <a actions hlmBtn size="sm" class="db-primary">Report a power problem</a>       <!-- 3 one primary -->
  </ui-page-header>
  <ui-tab-nav class="db-tabs" [tabs]="tabs" [active]="view()" queryParamsHandling="merge" />  <!-- no icons -->
  <div class="db-kpis"><ui-stat-tile wrap … /><ui-stat-tile wrap unavailable [value]="'Not reported'" … /></div>
  <div class="db-grid">
    <ui-panel [level]="2" [title]="…" [description]="…">
      <span actions hlmBadge>2026-27</span>
      <app-svg-donut [segments]="…" [format]="fmtCr" />                 <!-- ui-chart-legend built in -->
      <ui-source-note foot compact [sources]="…" [coverage]="…" />
    </ui-panel>
    <ui-panel [level]="2" [title]="…" [count]="rows.length"><ui-data-table … /></ui-panel>
  </div>
  <nav class="db-related">…</nav>                                         <!-- related pages -->
</ui-dashboard-page>
<!-- A tab page in a hub outlet: <div class="db-body"><p class="db-lead"><strong>…</strong> …</p> panels… </div> -->`,
  recordRow: `<li ui-record-row [kind]="i18n.t('MLA')">              <!-- inside a <ul> -->
  <img mark [src]="photo" alt="" />                      <!-- or <svg mark lucideUser aria-hidden="true"> -->
  <ng-container name>{{ name }}<small> · {{ party }}</small></ng-container>
  <p>{{ i18n.t('Assembly constituency') }}: <strong>{{ seat }}</strong></p>
  <ng-container links><a routerLink="…">Open record</a></ng-container>
</li>`,
  detailPage: `<ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Hospital')">
  <ui-breadcrumb [items]="[{ label: i18n.t('Hospitals'), link: '/hospitals' }, { label: d?.name ?? '' }]" />   <!-- always -->
  <ui-async class="dt-content" [state]="state()" …>                  <!-- not found: empty state + noindex, as before -->
    <ui-page-header class="dt-head" [title]="d.name | displayCase" [subtitle]="d.nameLocal">   <!-- no eyebrow -->
      <p meta class="dt-meta"><span><svg lucideMapPin aria-hidden="true"></svg>{{ d.district }}</span></p>
      <div meta class="dt-badges"><span hlmBadge>{{ type }}</span></div>
      <ui-source-note meta [asOf]="d.asOf" [sources]="…" />                       <!-- optional -->
      <a actions hlmBtn variant="outline" size="sm" class="dt-link">…</a>         <!-- secondary (≤2) -->
      <a actions hlmBtn size="sm" class="dt-primary" routerLink="/report" [queryParams]="{ …this record }">Report an issue here</a>
    </ui-page-header>
    <ui-tab-nav class="dt-tabs" … />                                   <!-- optional, link tabs -->
    <ui-notice class="dt-notice" … />                                  <!-- optional -->
    <div class="dt-kpis"><ui-stat-tile wrap … /><ui-stat-tile wrap value="—" … /></div>
    <div class="dt-body">
      <div class="dt-main"><ui-panel [level]="2" [title]="…">…</ui-panel></div>
      <aside class="dt-rail">                                          <!-- location / authority / contact / reps -->
        <ui-panel [level]="2" [title]="i18n.t('Location')">
          <ui-detail-map [lat]="d.lat" [lng]="d.lng" [title]="d.name" [district]="d.district" [address]="d.address" />
        </ui-panel>
      </aside>
    </div>
  </ui-async>
</ui-detail-page>`,
  formPage: `<ui-form-page>                                   <!-- /report, /feedback -->
  <ui-page-header class="fp-head" [title]="…" [description]="…" />           <!-- one h1 -->
  <ui-notice class="fp-notice" … />                                           <!-- optional -->
  <div class="fp-body">
    <div class="fp-main">
      <form hlmCard class="fp-card" (ngSubmit)="submit()">
        <div class="fp-field">…label + control…</div>                     <!-- ≤ --fp-field-max (46rem) -->
        <div class="fp-wide">…choice tiles…</div>                          <!-- full card width -->
        <app-duplicate-prompt class="fp-only-narrow" … />                  <!-- phones: next to the field -->
        <button hlmBtn type="submit" class="fp-submit">…</button>          <!-- ≥ 44px on phones -->
      </form>
    </div>
    <aside class="fp-rail">                                               <!-- drops below the form < 1024px -->
      <app-duplicate-prompt class="fp-only-wide" … />
      <ui-panel [level]="2" [title]="i18n.t('Where your report goes')">…</ui-panel>
    </aside>
  </div>
  <section class="fp-after">…history…</section>
</ui-form-page>`,
  prosePage: `<ui-prose-page>                                 <!-- /about, /privacy, /terms, /disclaimer (prerendered) -->
  <ui-page-header class="pp-head" [title]="…" [description]="…" />           <!-- left-aligned, one h1 -->
  <div class="pp-body">
    <div class="pp-main">                                                 <!-- prose ≤ 72ch, aligned left -->
      <ui-toc class="pp-toc-narrow" collapsible [items]="toc" />            <!-- phones: collapsed at the top -->
      <section id="s1-…">…</section>                                       <!-- ids match the toc items -->
    </div>
    <aside class="pp-rail">
      <ui-panel [level]="2" [title]="…">…</ui-panel>                         <!-- context panels first -->
      <ui-toc class="pp-toc" [items]="toc" />                              <!-- last; sticky; static list = prerender-safe -->
    </aside>
  </div>
</ui-prose-page>`,
  directoryCard: `<!-- People (Ministers, MLAs): portrait = fixed 4:5 photo frame, never stretched;
     subtitle = role line under the name; statsGrid = number-over-label cells. -->
<ui-list-card [title]="row.name" [link]="['/assemblies', row.slug]" chevron portrait statsGrid
  [subtitle]="row.position"
  [photo]="row.photoUrl" [photoAlt]="row.mlaName | displayCase" [initials]="'AC ' + row.acNumber">
  <ng-container badges><span hlmBadge variant="outline">AC 28</span></ng-container>
  <ng-container meta><span><svg lucideMapPin aria-hidden="true"></svg>{{ row.district }}</span></ng-container>
  <ng-container stats><span><strong>12</strong> Reports</span><span><strong>3</strong> Open</span></ng-container>
</ui-list-card>
<!-- ALL-CAPS source data: {{ name | displayCase }} · distinctParts([taluk, district]) drops repeats -->`,
  editableTable: `<tr hlmTr uiEditableRow [editing]="row.editing" [saving]="row.saving" (cancel)="cancel(row)">
  <td hlmTd>
    @if (row.editing) { <input hlmInput uiCellInput type="number" [attr.aria-label]="…" /> }
    @else { {{ row.value }} }
  </td>                       <!-- uiCellInput="sm" | "text" -->
  <td hlmTd uiActionsCell>     <!-- pinned right: Save stays on screen when the grid scrolls (th too) -->
    <ui-row-edit-actions [editing]="row.editing" [saving]="row.saving" [error]="row.error"
      [rowLabel]="row.name" (edit)="edit(row)" (save)="save(row)" (cancel)="cancel(row)">
      <button hlmBtn variant="ghost" size="xs">…</button>  <!-- extra read-mode actions -->
    </ui-row-edit-actions>
  </td>
</tr>`,
  staffPage: `<!-- Every staff portal: app-portal-shell owns the one <h1> (brand) + the role/scope chips.
     Header actions, always in this order: [portalExtras] context (Finance FY) · language ·
     theme · notifications (helm popover bell) · Citizen view · name · Sign out.
     Section nav = ui-tab-nav (link tabs, no icons; role gating stays in each portal). -->
<app-portal-shell [brand]="brand" [chips]="chips()" [navItems]="navItems()" />

<!-- A portal view: header level 2, then the round 1–4 patterns, panels level 3. -->
<ui-dashboard-page>                                   <!-- home / insights / registries -->
  <ui-page-header class="db-head" [level]="2" [title]="…" [description]="…" />
  <div class="db-kpis">…ui-stat-tile wrap…</div>
  <ui-panel [title]="…">…ui-data-table / bar list / donut…</ui-panel>
</ui-dashboard-page>

<!-- Work queue / map: the /issues board, contained in the portal column. -->
<ui-map-page contained>
  <ui-page-header class="mp-head" [level]="2" …><button actions hlmBtn variant="outline" size="sm">Export CSV</button></ui-page-header>
  <div class="mp-chips">saved views · Save current view</div>
  <div class="mp-filters">status · category · district · deadline · sort (last)</div>
  <div class="mp-count"><strong>1–25</strong> issues · select all</div>
  <ul class="mp-cards">…ui-list-card + checkbox…</ul>
  <ui-pager class="mp-pager" … />
  <ng-container mpMap><app-issues-map … /></ng-container>
  <ui-rank-panel mpRail [title]="i18n.t('Districts by open issues')" … (picked)="openQueue($event)" />
</ui-map-page>
<!-- Lists (hospitals, notifications) use ui-directory-page; records use ui-detail-page
     (inside a portal the record title is an h2 and "Back to queue" replaces the breadcrumb). -->`,
  page: `<ui-page width="narrow">
  <ui-page-header [title]="i18n.t('Roads & highways')" subtitle="சாலைகள்">
    <button hlmBtn actions>{{ i18n.t('Report an issue') }}</button>
  </ui-page-header>
  …
</ui-page>`,
  statTile: `<ui-stat-tile [value]="94" [label]="i18n.t('Unverified')" tone="pending"
  selectable [(selected)]="onlyUnverified" />
<!-- controlled: clicking the active tile clears the filter -->
<ui-stat-tile [value]="s.fixPending" [label]="i18n.t('Fix reported')" tone="fix"
  selectable controlled [selected]="status === 'fix_pending'" (press)="setStatus('fix_pending')" />
<ui-stat-tile [value]="128" [label]="i18n.t('Public reports')" [hint]="i18n.t('published on NammaTN')" />
<ui-stat-tile wrap [value]="pop" [label]="i18n.t('Population')" />
<ui-stat-tile value="100" [label]="i18n.t('Police')" href="tel:100" [ariaLabel]="i18n.t('Call') + ' 100'" />
<ui-stat-tile [value]="mine" [label]="i18n.t('Reported by you')" [link]="['/issues']" [queryParams]="{ mine: true }" />
<ui-stat-tile [label]="i18n.t('Resolved')" tone="resolved"><b value [appCountUp]="n">—</b></ui-stat-tile>`,
  filterChips: `<ui-filter-chips [options]="categories()" [(value)]="category"
  [ariaLabel]="i18n.t('Category')" />
<ui-filter-chips multiple wrap [options]="types()" [(value)]="selectedTypes" />
<!-- option.swatch = 'var(--heritage-era-chola)' draws a colour dot -->
<ui-filter-chips controlled [options]="cats()" [value]="category || 'all'"
  (picked)="setCategory($event === 'all' ? '' : $event)" />`,
  notice: `<ui-notice>{{ i18n.t('NammaTN is an independent civic platform…') }}</ui-notice>
<ui-notice tone="warn" [title]="i18n.t('Provisional data')">…</ui-notice>
<ui-notice tone="warn" boxed [icon]="'user-x'">…</ui-notice>  <!-- --nt-pad / --nt-size to tune -->
<ui-notice tone="brand" [title]="…">… <a actions hlmBtn size="sm" routerLink="/profile">…</a></ui-notice>  <!-- CTA slot -->`,
  listCard: `<ui-list-card [title]="issue.title" [description]="issue.text"
  [link]="['/issues', issue.id]" [trailing]="ago">
  <img media [src]="issue.photo" alt="" />
  <ng-container badges><span hlmBadge variant="pending">…</span></ng-container>
  <ng-container meta><span><svg lucideMapPin></svg>{{ issue.place }}</span></ng-container>
  <div aside>…</div>
</ui-list-card>
<ui-list-card dense [title]="u.name" [link]="['/police/offices', u.id]" [level]="4" />
<ui-list-card dense asideCompact [title]="site.name" [link]="['/heritage', site.slug]">
  <button aside hlmBtn variant="ghost" size="icon-sm" [attr.aria-label]="i18n.t('Show on map')">…</button>
</ui-list-card>`,
  breadcrumb: `<nav hlmBreadcrumb [attr.aria-label]="i18n.t('Breadcrumb')">
  <ol hlmBreadcrumbList>
    <li hlmBreadcrumbItem><a hlmBreadcrumbLink link="/heritage">{{ i18n.t('Heritage') }}</a></li>
    <li hlmBreadcrumbSeparator></li>
    <!-- in-page drill state with no URL: a button step -->
    <li hlmBreadcrumbItem><button hlmBreadcrumbButton (click)="reset()">{{ i18n.t('Tamil Nadu') }}</button></li>
    <li hlmBreadcrumbSeparator></li>
    <li hlmBreadcrumbItem><span hlmBreadcrumbPage>{{ name }}</span></li>
  </ol>
</nav>`,
  filterTag: `<ui-filter-tag [icon]="'map-pin'" (remove)="clearDistrict()">{{ name }}</ui-filter-tag>
<ui-filter-tag tone="locked"><strong>{{ seat }}</strong></ui-filter-tag>
<ui-filter-tag tone="link" [link]="['/issues', id]">{{ i18n.t('Open report') }} #{{ id }} →</ui-filter-tag>
<div hlmToggleGroup variant="segment" [spacing]="0" type="single" [nullable]="false" [(value)]="view">…</div>`,
  pager: `<ui-pager [page]="page()" [hasMore]="hasMore()" [lastPage]="lastPage()"
  [pageSize]="pageSize" [sizeLabel]="i18n.t('Issues per page')"
  (first)="firstPage()" (prev)="prevPage()" (next)="nextPage()" (last)="lastPageJump()"
  (pageSizeChange)="setPageSize($event)" />`,
  listQuery: `readonly list = urlListState({ q: '', type: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });
readonly filtered = computed(() => this.all().filter((h) =>
  (!this.list.get('type') || h.type === this.list.get('type')) && matchesQuery(this.list.get('q'), h.name)));
readonly view = computed(() => pageSlice(this.filtered(), this.list.page(), this.list.pageSize()));

<ui-pager [page]="view().page" [lastPage]="view().pageCount" [hasMore]="view().page < view().pageCount"
  [pageSize]="list.pageSize()" [pageSizes]="list.pageSizes"
  (first)="list.go(1)" (prev)="list.go(view().page - 1)" (next)="list.go(view().page + 1)"
  (last)="list.go(view().pageCount)" (pageSizeChange)="list.setPageSize($event)" />

// A second list on the same page pages on its own keys (?spage=&ssize=):
readonly sources = urlListState({}, { pageSize: 10, pageSizes: [10, 25, 50], pageKey: 'spage', sizeKey: 'ssize' });
<ui-data-table … [page]="sources.page()" (pageChange)="sources.go($event)"
  [pageSize]="sources.pageSize()" (pageSizeChange)="sources.setPageSize($event)" [pageSizes]="sources.pageSizes" />`,
  dataTable: `<ui-data-table [columns]="cols()" [rows]="rows()" [rowKey]="byId"
  [caption]="i18n.t('Open issues by district')" [(sort)]="sort" [(page)]="page">
  <ng-template uiCell="district" let-row>
    <a [routerLink]="['/districts', row.slug]">{{ row.district }}</a>
  </ng-template>
</ui-data-table>
<!-- server paging: mode="server" [total]="count()" + refetch on page/sort -->`,
  async: `<ui-async [state]="state()" [errorText]="i18n.t('Could not load hospitals.')"
  (retry)="reload()">
  …content, rendered when state() === 'ready'…
</ui-async>`,
  toast: `private readonly toast = inject(ToastService);
this.toast.success(this.i18n.t('Report saved'));
this.toast.error(this.i18n.t('Could not save the report'), { description });`,
  confirm: `private readonly confirm = inject(ConfirmService);
if (await this.confirm.ask({
  title: this.i18n.t('Delete this report?'),
  message: this.i18n.t('This cannot be undone.'),
  destructive: true,
})) { this.delete(); }`,
  prompt: `private readonly prompt = inject(PromptService);
const name = await this.prompt.ask({
  title: this.i18n.t('Save current view'),
  label: this.i18n.t('Name this view'),
  maxLength: 40,
});
if (name) { this.saveView(name); }   // null = cancelled`,
  panel: `<ui-panel [title]="i18n.t('By category')" [count]="rows().length">
  <button actions hlmBtn variant="outline" size="sm">View all</button>
  <app-bar-list [rows]="rows()" />
</ui-panel>
<!-- plain: no card chrome, for a ui-data-table / list section -->
<ui-panel plain [title]="i18n.t('Registry')" [count]="n">…</ui-panel>`,
  button: `<button hlmBtn>Primary</button>
<button hlmBtn variant="outline">Outline</button>
<ui-button variant="secondary" [loading]="saving()">Save</ui-button>
<!-- initial-bundle code (shell, theme toggle): same classes, no tailwind-merge -->
<button uiBtn variant="ghost" size="icon" aria-label="Menu">…</button>`,
  badge: `<span hlmBadge variant="pending">Unverified</span>
<span hlmBadge variant="outline">High</span>`,
  input: `<hlm-field>
  <label hlmFieldLabel for="t">Title</label>
  <input hlmInput id="t" />
  <hlm-field-description>…</hlm-field-description>
</hlm-field>`,
  select: `<select hlmSelect [(ngModel)]="size"><option>25</option></select>
<hlm-select [(value)]="district">
  <hlm-select-trigger><hlm-select-value /></hlm-select-trigger>
  <hlm-select-content *hlmSelectPortal>
    <hlm-select-item value="chennai">Chennai</hlm-select-item>
  </hlm-select-content>
</hlm-select>`,
  toggle: `<button hlmToggle variant="outline" [(state)]="bold">B</button>
<div hlmToggleGroup type="single" variant="outline" [value]="view()"
  (valueChange)="view.set($event)">
  <button hlmToggleGroupItem value="list">List</button>
</div>`,
  tabNav: `<nav hlmTabsNav variant="line" [attr.aria-label]="i18n.t('Sections')">
  <a hlmTabsLink routerLink="/government/departments" routerLinkActive #rla="routerLinkActive"
     [active]="rla.isActive" ariaCurrentWhenActive="page">{{ i18n.t('Departments') }}</a>
</nav>`,
  tabs: `<hlm-tabs tab="overview">
  <hlm-tabs-list><button hlmTabsTrigger="overview">Overview</button></hlm-tabs-list>
  <div hlmTabsContent="overview">…</div>
</hlm-tabs>`,
  overlay: `<hlm-dialog>
  <button hlmBtn hlmDialogTrigger>Open</button>
  <hlm-dialog-content *hlmDialogPortal="let ctx">…</hlm-dialog-content>
</hlm-dialog>`,
  menu: `<button hlmBtn [hlmDropdownMenuTrigger]="menu">Actions</button>
<ng-template #menu>
  <hlm-dropdown-menu><button hlmDropdownMenuItem>Share</button></hlm-dropdown-menu>
</ng-template>`,
  disclosure: `<hlm-accordion>
  <hlm-accordion-item>
    <hlm-accordion-trigger>How is this counted?</hlm-accordion-trigger>
    <hlm-accordion-content>…</hlm-accordion-content>
  </hlm-accordion-item>
</hlm-accordion>`,
  date: `<hlm-calendar [(date)]="day" />
<hlm-date-picker [date]="day()" (dateChange)="day.set($event)">…</hlm-date-picker>`,
  command: `<hlm-command>
  <hlm-command-input placeholder="Search" />
  <hlm-command-list>
    <button hlmCommandItem value="issues" (selected)="go('issues')">Issues</button>
  </hlm-command-list>
</hlm-command>`,
} as const;
