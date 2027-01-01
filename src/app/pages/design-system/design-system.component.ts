import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import {
  LucideBuilding2, LucideCalendarClock, LucideConstruction, LucideDroplets, LucideInfo, LucideLandmark, LucideLightbulb, LucideTrendingUp, LucideUser, LucideUserX,
  LucideMapPin, LucideSearch, LucideTrash2, LucideZap,
} from '@lucide/angular';
import { NgScrollbar } from 'ngx-scrollbar';
import { HlmAccordionImports } from '@spartan-ng/helm/accordion';
import { HlmAvatarImports } from '@spartan-ng/helm/avatar';
import { HlmBadgeImports } from '@spartan-ng/helm/badge';
import { HlmBreadcrumbImports } from '@spartan-ng/helm/breadcrumb';
import { HlmButtonImports } from '@spartan-ng/helm/button';
import { HlmCalendarImports } from '@spartan-ng/helm/calendar';
import { HlmCardImports } from '@spartan-ng/helm/card';
import { HlmCheckboxImports } from '@spartan-ng/helm/checkbox';
import { HlmCollapsibleImports } from '@spartan-ng/helm/collapsible';
import { HlmCommandImports } from '@spartan-ng/helm/command';
import { HlmDatePickerImports } from '@spartan-ng/helm/date-picker';
import { HlmDialogImports } from '@spartan-ng/helm/dialog';
import { HlmDropdownMenuImports } from '@spartan-ng/helm/dropdown-menu';
import { HlmFieldImports } from '@spartan-ng/helm/field';
import { HlmHoverCardImports } from '@spartan-ng/helm/hover-card';
import { HlmInputImports } from '@spartan-ng/helm/input';
import { HlmInputGroupImports } from '@spartan-ng/helm/input-group';
import { HlmLabelImports } from '@spartan-ng/helm/label';
import { HlmPopoverImports } from '@spartan-ng/helm/popover';
import { HlmProgressImports } from '@spartan-ng/helm/progress';
import { HlmRadioGroupImports } from '@spartan-ng/helm/radio-group';
import { HlmScrollAreaImports } from '@spartan-ng/helm/scroll-area';
import { HlmSelectImports } from '@spartan-ng/helm/select';
import { HlmSeparatorImports } from '@spartan-ng/helm/separator';
import { HlmSheetImports } from '@spartan-ng/helm/sheet';
import { HlmSkeletonImports } from '@spartan-ng/helm/skeleton';
import { HlmSpinnerImports } from '@spartan-ng/helm/spinner';
import { HlmSwitchImports } from '@spartan-ng/helm/switch';
import { HlmTabsImports } from '@spartan-ng/helm/tabs';
import { HlmTextareaImports } from '@spartan-ng/helm/textarea';
import { HlmToggleImports } from '@spartan-ng/helm/toggle';
import { HlmToggleGroupImports } from '@spartan-ng/helm/toggle-group';
import { HlmTooltipImports } from '@spartan-ng/helm/tooltip';
import { HlmTableImports } from '@spartan-ng/helm/table';
import { MetaService } from '../../core/meta/meta.service';
import { ThemeService } from '../../core/theme/theme.service';
import { AlertComponent } from '../../ui/alert.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ComboboxComponent, type ComboboxOption } from '../../ui/combobox.component';
import { ConfirmService } from '../../ui/confirm.service';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn, type DataTableSort } from '../../ui/data-table.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { PagerComponent } from '../../ui/pager.component';
import { MapPageComponent } from '../../ui/map-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PageComponent } from '../../ui/page.component';
import { SelectDirective } from '../../ui/select.directive';
import { CallButtonComponent } from '../../ui/call-button.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { PanelComponent } from '../../ui/panel.component';
import { PromptService } from '../../ui/prompt.service';
import { SNIPPETS } from './design-system.snippets';
import { UiEditableTableImports } from '../../ui/editable-table';
import { UiBtn } from '../../ui/ui-btn.directive';
import { matchesQuery, pageSlice } from '../../ui/list-query';
import { RankPanelComponent, type RankRow } from '../../ui/rank-panel.component';
import type { MapLegendGroup } from '../../ui/map/map-frame.component';
import { TnPointMapComponent } from '../../shared/maps/tn-point-map.component';
import type { MapPoint } from '../../shared/maps/tn-point-map.component';
import { injectMapI18n } from '../../ui/map/map.i18n';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { DisplayCasePipe } from '../../ui/display-text';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { RecordRowComponent } from '../../ui/record-row.component';
import { FormPageComponent } from '../../ui/layout/form-page.component';
import { injectLayoutI18n } from '../../ui/layout/layout.i18n';
import { ProsePageComponent } from '../../ui/layout/prose-page.component';
import { TocComponent, type TocItem } from '../../ui/layout/toc.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { injectStaffI18n } from '../../ui/staff/staff.i18n';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { ChartLegendComponent, type ChartLegendItem } from '../../ui/chart-legend.component';
import { SvgDonutComponent, type DonutSegment } from '../../shared/charts/svg-donut.component';

interface DemoRow {
  id: number;
  district: string;
  open: number;
  resolved: number;
  rate: number;
}

/**
 * /design-system — the living reference for the spartan/ui layer: every helm
 * component, every `src/app/ui` page pattern and the token scales, in light /
 * dark and EN / தமிழ். Public but noindex, not in the sitemap or the sidebar.
 */
@Component({
  selector: 'app-design-system',
  imports: [
    CallButtonComponent, DatePipe, FormsModule, RouterLink,
    LucideSearch, LucideMapPin, LucideBuilding2, LucideCalendarClock, LucideLandmark, LucideUser,
    NgScrollbar,
    HlmAccordionImports, HlmAvatarImports, HlmBadgeImports, HlmBreadcrumbImports, HlmButtonImports,
    HlmCalendarImports, HlmCardImports, HlmCheckboxImports, HlmCollapsibleImports, HlmCommandImports,
    HlmDatePickerImports, HlmDialogImports, HlmDropdownMenuImports, HlmFieldImports, HlmHoverCardImports,
    HlmInputImports, HlmInputGroupImports, HlmLabelImports, HlmPopoverImports, HlmProgressImports,
    HlmRadioGroupImports, HlmScrollAreaImports, HlmSelectImports, HlmSeparatorImports, HlmSheetImports,
    HlmSkeletonImports, HlmSpinnerImports, HlmSwitchImports, HlmTabsImports, HlmTextareaImports,
    HlmToggleImports, HlmToggleGroupImports, HlmTooltipImports,
    AlertComponent, AsyncComponent, ComboboxComponent, DataTableComponent, DataTableCellDirective,
    FilterChipsComponent, ListCardComponent, NoticeComponent, MapPageComponent, PageComponent, PageHeaderComponent, RankPanelComponent, TnPointMapComponent,
    SelectDirective, StatTileComponent, FilterTagComponent, PagerComponent, PanelComponent,
    UiEditableTableImports, UiBtn, HlmTableImports,
    DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, DisplayCasePipe,
    DashboardPageComponent, SourceNoteComponent, TabNavComponent, ChartLegendComponent, SvgDonutComponent,
    BreadcrumbComponent, DetailMapComponent, DetailPageComponent, RecordRowComponent,
    FormPageComponent, ProsePageComponent, TocComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  templateUrl: './design-system.component.html',
  styleUrl: './design-system.component.css',
})
export class DesignSystemComponent implements OnInit {
  protected readonly i18n = injectMapI18n();
  private readonly dirI18n = injectDirectoryI18n();
  private readonly dashI18n = injectDashboardI18n();
  private readonly detailI18n = injectDetailI18n();
  private readonly layoutI18n = injectLayoutI18n();

  /** ui-prose-page demo: the "On this page" list for its two sample sections. */
  protected readonly proseDemoToc = computed<TocItem[]>(() => {
    this.i18n.lang();
    return [
      { id: 'ds-pp-one', label: this.i18n.t('Section one') },
      { id: 'ds-pp-two', label: this.i18n.t('Section two') },
    ];
  });

  /** ui-dashboard-page demo: query-param tabs (?dstab=), a donut, a table panel and a key. */
  private readonly dsQuery = toSignal(inject(ActivatedRoute).queryParamMap);
  protected readonly dashDemoTab = computed(() => this.dsQuery()?.get('dstab') || 'overview');
  protected readonly dashDemoTabs = computed<UiTab[]>(() => [
    { key: 'overview', label: this.i18n.t('Overview tab'), queryParams: { dstab: null }, count: 4 },
    { key: 'records', label: this.i18n.t('Records tab'), queryParams: { dstab: 'records' }, count: 128 },
  ]);
  protected readonly dashDemoDonut = computed<DonutSegment[]>(() => [
    { label: this.i18n.t('Own tax'), value: 226740, colorVar: '--brand' },
    { label: this.i18n.t('Central devolution'), value: 62531, colorVar: '--status-reported-fg' },
    { label: this.i18n.t('Grants'), value: 32921, colorVar: '--status-resolved-fg' },
  ]);
  protected readonly dashDemoKey = computed<ChartLegendItem[]>(() => [
    { label: this.i18n.t('Published estimate'), colorVar: '--brand' },
    { label: this.i18n.t('Mapped allocation'), colorVar: '--status-pending-fg' },
    { label: this.i18n.t('Evidence-linked actual'), colorVar: '--status-resolved-fg' },
  ]);

  /** ui-directory-page demo data (TN Police data arrives ALL CAPS — shown via displayCase). */
  protected readonly dirDemoChips = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All'), count: 1602 },
    { value: 'women', label: this.i18n.t('All-Women'), count: 18 },
    { value: 'cyber', label: this.i18n.t('Cyber Crime'), count: 0 },
  ]);
  protected readonly dirDemoPlaces = [
    { name: 'Abhiramapuram', place: 'CHENNAI', officers: 12 },
    { name: 'Achanpudur', place: 'Kadayanallur · Tenkasi', officers: 9 },
    { name: 'Adyar J2', place: 'CHENNAI', officers: 15 },
  ];
  protected readonly dirDemoPeople = [
    { name: 'M.HARISH', role: 'MEMBER OF THE LEGISLATIVE ASSEMBLY', initials: 'MH', ac: 28, place: 'Kanchipuram', reports: 1, open: 1 },
    { name: 'C. Joseph Vijay', role: 'Chief Minister', initials: 'CJ', ac: 13, place: 'Chennai', reports: 4, open: 2 },
  ];
  protected readonly theme = inject(ThemeService);
  private readonly meta = inject(MetaService);
  private readonly toast = inject(ToastService);
  private readonly confirmSvc = inject(ConfirmService);
  private readonly promptSvc = inject(PromptService);

  // ── Map frame demo (ui-map-frame via app-tn-point-map) ──────────────────────
  protected readonly mapDemoPoints: MapPoint[] = [
    { id: 1, lat: 13.08, lng: 80.27, color: '--heritage-era-colonial', title: 'Chennai', sub: 'Colonial' },
    { id: 2, lat: 10.78, lng: 79.13, color: '--heritage-era-chola', title: 'Thanjavur', sub: 'Chola', radius: 7, halo: '--civic' },
    { id: 3, lat: 9.92, lng: 78.12, color: '--heritage-era-nayak', title: 'Madurai', sub: 'Nayak' },
    { id: 4, lat: 12.62, lng: 80.19, color: '--heritage-era-pallava', title: 'Mamallapuram', sub: 'Pallava' },
    { id: 5, lat: 11.0, lng: 76.96, color: '--heritage-era-modern', title: 'Coimbatore', sub: 'Modern' },
  ];
  protected readonly mapDemoLegend = computed<MapLegendGroup[]>(() => [
    {
      title: this.i18n.t('Era'),
      rows: [
        { label: 'Pallava', color: 'var(--heritage-era-pallava)' },
        { label: 'Chola', color: 'var(--heritage-era-chola)' },
        { label: 'Nayak', color: 'var(--heritage-era-nayak)' },
        { label: 'Colonial', color: 'var(--heritage-era-colonial)' },
        { label: 'Modern', color: 'var(--heritage-era-modern)' },
      ],
    },
    { title: this.i18n.t('Marker'), rows: [{ label: this.i18n.t('Flagship site'), color: 'var(--civic)', mark: 'ring' }] },
  ]);
  protected readonly rankDemoRows: RankRow[] = [
    { key: 'chennai', label: 'Chennai', value: 48 },
    { key: 'madurai', label: 'Madurai', value: 31 },
    { key: 'coimbatore', label: 'Coimbatore', value: 22 },
    { key: 'salem', label: 'Salem', value: 9 },
  ];
  protected readonly rankDemoSelected = signal<string | null>(null);

  protected readonly snippets = SNIPPETS;
  private readonly staffI18n = injectStaffI18n();
  protected readonly staffViews: FilterChipOption[] = [
    { value: 'all', label: this.i18n.t('All') }, { value: 'unverified', label: this.i18n.t('Unverified') }, { value: 'resolved', label: this.i18n.t('Resolved') },
  ];
  protected readonly staffRank = [
    { key: 'chn', label: 'Chennai', value: 14 }, { key: 'cbe', label: 'Coimbatore', value: 9 }, { key: 'mdu', label: 'Madurai', value: 4 },
  ];

  // Editable-table demo: local rows; "save" fakes a short round trip.
  protected readonly editRows = signal([
    { id: 1, district: 'Chennai', open: 19, draft: '19', editing: false, saving: false, error: '' },
    { id: 2, district: 'Madurai', open: 7, draft: '7', editing: false, saving: false, error: '' },
  ]);
  private patchRow(id: number, patch: Partial<{ open: number; draft: string; editing: boolean; saving: boolean; error: string }>): void {
    this.editRows.update((rows) => rows.map((r) => (r.id === id ? { ...r, ...patch } : r)));
  }
  protected startEdit(id: number): void {
    const r = this.editRows().find((x) => x.id === id);
    if (r) this.patchRow(id, { editing: true, draft: String(r.open), error: '' });
  }
  protected setDraft(id: number, value: string): void { this.patchRow(id, { draft: value }); }
  protected cancelEdit(id: number): void { this.patchRow(id, { editing: false, error: '' }); }
  protected saveEdit(id: number): void {
    const r = this.editRows().find((x) => x.id === id);
    if (!r) return;
    const n = Number(r.draft);
    if (!Number.isFinite(n) || n < 0 || r.draft.trim() === '') {
      this.patchRow(id, { error: this.i18n.t('Enter a number of 0 or more.') });
      return;
    }
    this.patchRow(id, { saving: true, error: '' });
    setTimeout(() => this.patchRow(id, { saving: false, editing: false, open: n }), 600);
  }
  protected readonly infoIcon = LucideInfo;
  protected readonly trendIcon = LucideTrendingUp;
  protected readonly userIcon = LucideUserX;
  protected readonly pinIcon = LucideMapPin;
  protected readonly tagRemoved = signal(0);
  protected readonly segment = signal('list');
  protected readonly pagerPage = signal(1);
  protected readonly pagerSize = signal(25);
  // urlListState demo — local signals here so the reference page's own URL stays put.
  private readonly pagedAll = ['Ariyalur', 'Chengalpattu', 'Chennai', 'Coimbatore', 'Cuddalore', 'Dharmapuri', 'Dindigul',
    'Erode', 'Kallakurichi', 'Kancheepuram', 'Kanniyakumari', 'Karur', 'Krishnagiri', 'Madurai', 'Mayiladuthurai',
    'Nagapattinam', 'Namakkal', 'Nilgiris', 'Perambalur', 'Pudukkottai', 'Ramanathapuram', 'Ranipet', 'Salem'];
  protected readonly pagedQ = signal('');
  protected readonly pagedPage = signal(1);
  protected readonly paged = computed(() =>
    pageSlice(this.pagedAll.filter((d) => matchesQuery(this.pagedQ(), d)), this.pagedPage(), 6));

  // ── Foundations ───────────────────────────────────────────────────────────
  protected readonly colorGroups = [
    { title: 'Surfaces', tokens: ['--surface-page', '--surface-muted', '--surface-card', '--surface-hover', '--surface-selected', '--surface-sand'] },
    { title: 'Text', tokens: ['--text-primary', '--text-secondary', '--text-muted', '--text-brand', '--text-civic'] },
    { title: 'Brand & civic', tokens: ['--brand', '--brand-fill', '--control-selected', '--brand-soft', '--civic', '--civic-soft'] },
    { title: 'Status', tokens: ['--status-reported-fg', '--status-verified-fg', '--status-pending-fg', '--status-resolved-fg', '--status-disputed-fg', '--status-critical-fg'] },
    { title: 'Borders', tokens: ['--border-soft', '--border-default', '--border-strong', '--border-focus'] },
    { title: 'Heritage eras (data)', tokens: ['--heritage-era-sangam', '--heritage-era-pallava', '--heritage-era-chola', '--heritage-era-pandya', '--heritage-era-nayak', '--heritage-era-colonial', '--heritage-era-modern', '--heritage-era-natural', '--heritage-unesco'] },
  ] as const;

  protected readonly radii = [
    { name: 'ds-sm', cls: 'rounded-ds-sm', value: '0.5rem', use: 'Controls, rows, pager buttons' },
    { name: 'ds-md', cls: 'rounded-ds-md', value: '0.7rem', use: 'Stat tiles, thumbnails, notes' },
    { name: 'ds-lg', cls: 'rounded-ds-lg', value: '0.9rem', use: 'Cards, empty states, tables' },
    { name: 'ds-pill', cls: 'rounded-ds-pill', value: '9999px', use: 'Chips and badges' },
  ] as const;

  protected readonly typeScale = [
    { name: 'page-title', cls: 'text-ds-page-title', spec: '1.25rem · 700', sample: 'Citizen issues' },
    { name: 'section-title', cls: 'text-ds-section-title', spec: '1rem · 700', sample: 'Hotspots' },
    { name: 'card-title', cls: 'text-ds-card-title', spec: '1rem · 650', sample: 'Garbage dumped in front of house' },
    { name: 'stat', cls: 'text-ds-stat', spec: '1.3rem · 700', sample: '112 issues' },
    { name: 'body', cls: 'text-ds-body', spec: '0.86rem · 400', sample: 'Reports are classified for public tracking.' },
    { name: 'label', cls: 'text-ds-label', spec: '0.82rem · 600', sample: 'Roads & potholes' },
    { name: 'meta', cls: 'text-ds-meta', spec: '0.78rem · 500', sample: 'Rural Development and Panchayat Raj' },
    { name: 'tagline', cls: 'text-ds-tagline', spec: '0.75rem · 600', sample: '9h ago' },
    { name: 'micro', cls: 'text-ds-micro', spec: '0.72rem · 600', sample: 'Unverified' },
  ] as const;

  protected readonly shadows = [
    { name: 'ds-xs', cls: 'shadow-ds-xs' },
    { name: 'ds-md', cls: 'shadow-ds-md' },
  ] as const;
  protected readonly spaces = [
    { name: '2xs', value: '0.25rem' }, { name: 'xs', value: '0.45rem' }, { name: 'sm', value: '0.6rem' },
    { name: 'md', value: '0.8rem' }, { name: 'lg', value: '1rem' }, { name: 'xl', value: '1.5rem' }, { name: '2xl', value: '2rem' },
  ] as const;

  // ── Patterns ─────────────────────────────────────────────────────────────
  protected readonly statusFilter = signal<string | null>(null);
  protected toggleStatus(s: string): void {
    this.statusFilter.set(this.statusFilter() === s ? null : s);
  }
  protected pickCategory(v: string): void {
    this.category.set(this.category() === v ? 'all' : v);
  }
  protected readonly category = signal<string | string[] | null>('all');
  protected readonly facilityTypes = signal<string | string[] | null>(['phc']);
  protected readonly categoryOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All'), count: 112 },
    { value: 'roads', label: this.i18n.t('Roads & Potholes'), icon: LucideConstruction, count: 42, accent: 'var(--earth-ochre)', accentBg: 'var(--amber-50)' },
    { value: 'garbage', label: this.i18n.t('Garbage & Sanitation'), icon: LucideTrash2, count: 12, accent: 'var(--red-600)', accentBg: 'var(--red-50)' },
    { value: 'water', label: this.i18n.t('Water Supply'), icon: LucideDroplets, count: 9, accent: 'var(--earth-teal)', accentBg: 'var(--teal-50)' },
    { value: 'power', label: this.i18n.t('Electricity / Power'), icon: LucideZap, count: 7, accent: 'var(--earth-clay)', accentBg: 'var(--orange-50)' },
    { value: 'lights', label: this.i18n.t('Streetlights'), icon: LucideLightbulb, count: 4, accent: 'var(--amber-700)', accentBg: 'var(--amber-50)' },
  ]);
  /** `swatch`: a colour-dot chip (data-colour classes — heritage eras). */
  protected readonly era = signal<string | string[] | null>('all');
  protected readonly eraOptions = computed<FilterChipOption[]>(() => [
    { value: 'all', label: this.i18n.t('All eras'), count: 93 },
    { value: 'pallava', label: this.i18n.t('Pallava'), swatch: 'var(--heritage-era-pallava)', count: 9 },
    { value: 'chola', label: this.i18n.t('Chola'), swatch: 'var(--heritage-era-chola)', count: 14 },
    { value: 'nayak', label: this.i18n.t('Nayak'), swatch: 'var(--heritage-era-nayak)', count: 17 },
  ]);
  /** hlmBreadcrumbButton demo — in-page drill state (no URL). */
  protected readonly crumbDistrict = signal(true);
  protected readonly facilityOptions = computed<FilterChipOption[]>(() => [
    { value: 'phc', label: this.i18n.t('Primary health centre') },
    { value: 'gh', label: this.i18n.t('Government hospital') },
    { value: 'mch', label: this.i18n.t('Medical college hospital') },
  ]);

  protected readonly asyncState = signal<AsyncState>('loading');
  protected readonly asyncStates: AsyncState[] = ['loading', 'empty', 'error', 'ready'];

  protected readonly tableRows: DemoRow[] = [
    { id: 1, district: 'Chennai', open: 19, resolved: 4, rate: 17 },
    { id: 2, district: 'Chengalpattu', open: 12, resolved: 2, rate: 14 },
    { id: 3, district: 'Coimbatore', open: 10, resolved: 3, rate: 23 },
    { id: 4, district: 'Tiruppur', open: 8, resolved: 1, rate: 11 },
    { id: 5, district: 'Thiruvallur', open: 8, resolved: 0, rate: 0 },
    { id: 6, district: 'Madurai', open: 5, resolved: 2, rate: 29 },
    { id: 7, district: 'Salem', open: 4, resolved: 1, rate: 20 },
    { id: 8, district: 'Tiruchirappalli', open: 3, resolved: 2, rate: 40 },
  ];
  protected get dashDemoRows(): DemoRow[] { return this.tableRows.slice(0, 3); }
  protected readonly tableColumns = computed<DataTableColumn<DemoRow>[]>(() => [
    { key: 'district', header: this.i18n.t('District'), sortable: true },
    { key: 'open', header: this.i18n.t('Open'), sortable: true, align: 'end' },
    { key: 'resolved', header: this.i18n.t('Resolved'), sortable: true, align: 'end' },
    { key: 'rate', header: this.i18n.t('Resolved rate'), sortable: true, align: 'end' },
  ]);
  protected readonly tableSort = signal<DataTableSort | null>({ key: 'open', dir: 'desc' });
  protected readonly tablePage = signal(1);
  protected readonly tablePageSize = signal(5);
  protected readonly rowKey = (r: DemoRow) => r.id;

  // ── Feedback ─────────────────────────────────────────────────────────────
  protected readonly confirmResult = signal<string>('');
  protected readonly promptResult = signal<string>('');

  // ── Components ───────────────────────────────────────────────────────────
  protected readonly toggleBold = signal(false);
  protected readonly view = signal<string | string[] | null>('list');
  protected readonly checked = signal(true);
  protected readonly switchOn = signal(false);
  protected readonly radio = signal('weekly');
  protected readonly selectValue = signal<string | null>('chennai');
  protected readonly nativeSelect = signal('25');
  protected readonly districtLabel = (v: unknown): string =>
    this.i18n.t(({ chennai: 'Chennai', coimbatore: 'Coimbatore', madurai: 'Madurai' } as Record<string, string>)[String(v)] ?? String(v));
  protected readonly calendarDate = signal<Date>(new Date(2026, 10, 15));
  protected readonly pickerDate = signal<Date | undefined>(undefined);
  protected readonly comboValue = signal('');
  protected readonly comboOptions: ComboboxOption[] = [
    { value: 'Health and Family Welfare' },
    { value: 'Highways and Minor Ports' },
    { value: 'Home, Prohibition and Excise' },
    { value: 'Housing and Urban Development' },
    { value: 'Rural Development and Panchayat Raj' },
    { value: 'School Education' },
  ];
  protected readonly collapsibleOpen = signal(false);
  protected readonly progress = 62;
  protected readonly scrollItems = Array.from({ length: 24 }, (_, i) => i + 1);
  protected readonly lastCommand = signal('');

  ngOnInit(): void {
    // Reference page: keep it out of search results (also not in the sitemap).
    this.meta.noindex();
  }

  protected setTheme(v: unknown): void {
    if (v === 'light' || v === 'dark') this.theme.set(v);
  }

  protected setLang(v: unknown): void {
    if ((v === 'en' || v === 'ta') && v !== this.i18n.lang()) this.i18n.toggle();
  }

  protected showToast(kind: 'success' | 'error' | 'info'): void {
    if (kind === 'success') this.toast.success(this.i18n.t('Report saved'), { description: this.i18n.t('You can track it from your profile.') });
    else if (kind === 'error') this.toast.error(this.i18n.t('Could not save the report'), { description: this.i18n.t('Check your connection and try again.') });
    else this.toast.info(this.i18n.t('Link copied'));
  }

  protected async askConfirm(destructive: boolean): Promise<void> {
    const ok = await this.confirmSvc.ask(
      destructive
        ? { title: this.i18n.t('Delete this report?'), message: this.i18n.t('This cannot be undone.'), confirmLabel: this.i18n.t('Delete'), destructive: true }
        : { title: this.i18n.t('Follow this issue?'), message: this.i18n.t('You will be notified when its status changes.') },
    );
    this.confirmResult.set(ok ? this.i18n.t('Confirmed') : this.i18n.t('Cancelled'));
  }

  protected async askPrompt(): Promise<void> {
    const name = await this.promptSvc.ask({
      title: this.i18n.t('Save current view'),
      message: this.i18n.t('Saves the current filters as a chip above the queue, on this device.'),
      label: this.i18n.t('Name this view'),
      maxLength: 40,
    });
    this.promptResult.set(name ? `${this.i18n.t('View saved')}: ${name}` : this.i18n.t('Cancelled'));
  }

  protected setAsyncState(v: unknown): void {
    if (typeof v === 'string' && (this.asyncStates as string[]).includes(v)) this.asyncState.set(v as AsyncState);
  }

  protected asyncLabel(s: AsyncState): string {
    return { loading: this.i18n.t('Loading'), empty: this.i18n.t('Empty'), error: this.i18n.t('Error'), ready: this.i18n.t('Ready') }[s];
  }

  protected tokenValue(name: string): string {
    return `var(${name})`;
  }
}
