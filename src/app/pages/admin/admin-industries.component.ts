import { DatePipe, DecimalPipe } from '@angular/common';
import {
  ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import {
  LucideCheck,
  LucideClipboardList,
  LucideDatabase,
  LucideExternalLink,
  LucideFactory,
  LucideFileCheck2,
  LucideMapPin,
  LucidePlus,
  LucideRefreshCw,
  LucideSave,
  LucideTriangleAlert,
  LucideUpload,
  LucideX,
} from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { finalize, forkJoin } from 'rxjs';
import { injectAdminI18n } from './admin.i18n';
import { IndustriesService } from '../../core/industries/industries.service';
import {
  IndustriesOverview,
  IndustryCandidate,
  InvestmentMou,
} from '../../core/industries/industries.models';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { ConfirmService } from '../../ui/confirm.service';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { InputDirective } from '../../ui/input.directive';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PagerComponent } from '../../ui/pager.component';
import { SelectDirective } from '../../ui/select.directive';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { ToastService } from '../../ui/toast.service';
import { AdminNavComponent } from './admin-nav.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { ActivatedRoute as TabRoute } from '@angular/router';
import { takeUntilDestroyed as tabUntilDestroyed } from '@angular/core/rxjs-interop';

type DeskPanel = 'capture' | 'review' | 'progress' | 'gaps' | 'sources';
type SyncKey = 'udyam' | 'sipcot';

const PANELS: readonly DeskPanel[] = ['capture', 'review', 'progress', 'gaps', 'sources'];
const CANDIDATE_SIZES = [10, 25, 50] as const;
const SOURCE_SIZES = [10, 25, 50] as const;

/** English stage labels (translated at render) — same wording as the public observatory. */
const STAGE_LABELS: Record<string, string> = {
  status_not_published: 'Status not published',
  awaiting_details: 'Awaiting project details',
  site_identification: 'Site identification',
  approvals: 'Approvals',
  land_allotted: 'Land allotted',
  construction: 'Construction',
  operations: 'Operations',
  stalled: 'Stalled / blocked',
  withdrawn: 'Withdrawn',
};

const SOURCE_KIND_LABELS: Record<string, string> = {
  official: 'Official',
  operator: 'Operator / company',
  derived: 'Derived',
};

function localISODate(): string {
  const now = new Date();
  const month = `${now.getMonth() + 1}`.padStart(2, '0');
  const day = `${now.getDate()}`.padStart(2, '0');
  return `${now.getFullYear()}-${month}-${day}`;
}

/**
 * /admin/industries — the Industries Data Desk: open an investment-event
 * shell, stage agreement rows (CSV) into a private review queue, accept or
 * reject them against evidence, append milestones, record gaps and keep the
 * source register. Candidate and source lists are paged on the URL
 * (`?page=&size=` / `?spage=&ssize=`).
 */

@Component({
  selector: 'app-admin-industries',
  imports: [
    TabNavComponent,
    DatePipe, DecimalPipe, FormsModule, RouterLink,
    DashboardPageComponent, PageHeaderComponent, AdminNavComponent, NoticeComponent, AsyncComponent, EmptyStateComponent,
    ListCardComponent, PagerComponent, StatTileComponent, InputDirective, SelectDirective,
    HlmBadge, HlmButton, HlmCard, HlmCheckbox, HlmLabel, HlmSpinner,
    LucideCheck, LucideClipboardList, LucideDatabase, LucideExternalLink, LucideFactory, LucideFileCheck2,
    LucideMapPin, LucidePlus, LucideRefreshCw, LucideSave, LucideTriangleAlert, LucideUpload, LucideX,
  ],
  templateUrl: './admin-industries.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './admin-industries.component.css',
})
export class AdminIndustriesComponent implements OnInit {
  private readonly industries = inject(IndustriesService);
  private readonly toast = inject(ToastService);
  private readonly confirm = inject(ConfirmService);
  private readonly cdr = inject(ChangeDetectorRef);
  readonly i18n = injectAdminI18n();

  readonly icons = { fileCheck: LucideFileCheck2, alert: LucideTriangleAlert };

  readonly panels: { key: DeskPanel; label: string }[] = [
    { key: 'capture', label: 'Event capture' },
    { key: 'review', label: 'Evidence review' },
    { key: 'progress', label: 'Project progress' },
    { key: 'gaps', label: 'Issues & gaps' },
    { key: 'sources', label: 'Source register' },
  ];

  readonly projectStages = Object.keys(STAGE_LABELS);

  activePanel = signal<DeskPanel>('capture');
  readonly tabNav = computed<UiTab[]>(() => this.panels.map((p) => ({
    key: p.key, label: this.i18n.t(p.label), queryParams: { tab: p.key === 'capture' ? null : p.key }, count: this.panelCount(p.key),
  })));
  /** Section tabs are links on `?tab=` (ui-tab-nav): Back / Forward and deep links switch them. */
  private readonly tabSync = inject(TabRoute).queryParamMap.pipe(tabUntilDestroyed()).subscribe((p) => {
    const t = p.get('tab') ?? 'capture';   // no ?tab= → the first tab (Back to the bare URL)
    if ((PANELS as readonly string[]).includes(t)) this.setPanel(t);
  });

  overview = signal<IndustriesOverview | null>(null);
  candidates = signal<IndustryCandidate[]>([]);
  loading = signal(true);
  loadFailed = signal(false);
  running = signal<string | null>(null);
  reviewNotes: Record<number, string> = {};

  readonly districts = computed(() => this.overview()?.districts ?? []);
  readonly sources = computed(() => this.overview()?.sources ?? []);
  readonly mous = computed(() => this.overview()?.mous ?? []);
  readonly verifiedMous = computed(() =>
    this.mous().filter((mou) => mou.verificationState === 'verified'),
  );
  readonly staleMous = computed(() =>
    this.verifiedMous().filter((mou) => mou.implementationStatusGap),
  );

  /** Loading / error only matter before the first overview arrives; refresh errors toast. */
  readonly deskState = computed<AsyncState>(() => {
    if (this.overview()) return 'ready';
    if (this.loadFailed()) return 'error';
    return 'loading';
  });

  readonly candidateSizes = CANDIDATE_SIZES;
  readonly sourceSizes = SOURCE_SIZES;
  readonly candidateList = urlListState({}, { pageSize: CANDIDATE_SIZES[0], pageSizes: CANDIDATE_SIZES });
  readonly sourceList = urlListState({}, { pageSize: SOURCE_SIZES[0], pageSizes: SOURCE_SIZES, pageKey: 'spage', sizeKey: 'ssize' });
  readonly candidateView = computed(() => pageSlice(this.candidates(), this.candidateList.page(), this.candidateList.pageSize()));
  readonly sourceView = computed(() => pageSlice(this.sources(), this.sourceList.page(), this.sourceList.pageSize()));

  private eventFormHydrated = false;

  readonly csvHeader =
    'external_ref,title,company,sector,event_slug,signed_on,agreement_status,project_stage,committed_investment_crore,committed_jobs,district_lgd_codes,source_key,source_url,evidence_note,status_as_of';

  csvText = [
    this.csvHeader,
    'vettri-2026-001,Agreement title,Company name,Manufacturing,vettri-conclave-2026,' + localISODate() + ',signed,status_not_published,,,568,vettri-conclave-2026-source,https://example.gov.in/release,Replace with the official evidence note,' + localISODate(),
  ].join('\n');

  eventForm = {
    slug: 'vettri-conclave-2026',
    name: 'Vettri Conclave 2026',
    occurredOn: localISODate(),
    venue: '',
    description: 'Investment event capture shell. Agreement records remain private until reviewed.',
    captureStatus: 'capture_open',
    verificationState: 'candidate',
    sourceKey: '',
    sourceUrl: '',
    public: false,
  };

  sourceForm = {
    key: 'vettri-conclave-2026-source',
    name: 'Vettri Conclave 2026 official release',
    publisher: 'Government of Tamil Nadu',
    url: '',
    resourceId: '',
    kind: 'official',
    cadence: 'event',
    methodologyNote: 'Official release or signed agreement register used to verify each published record.',
    licenceNote: '',
    dataAsOf: localISODate(),
  };

  milestoneForm = {
    mouId: null as number | null,
    stage: 'site_identification',
    milestoneStatus: 'completed',
    milestoneOn: localISODate(),
    note: '',
    sourceKey: '',
    sourceUrl: '',
  };

  constraintForm = {
    districtLgd: null as number | null,
    mouId: null as number | null,
    category: 'land',
    severity: 'medium',
    title: '',
    detail: '',
    status: 'open',
    owner: '',
    sourceKey: '',
    sourceUrl: '',
    raisedOn: localISODate(),
    public: false,
  };

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.loadFailed.set(false);
    forkJoin({ overview: this.industries.overview(), candidates: this.industries.candidates() })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: ({ overview, candidates }) => {
          this.overview.set(overview);
          this.candidates.set(candidates);
          if (!this.eventFormHydrated) {
            const event = overview.events.find((item) => item.slug === 'vettri-conclave-2026');
            if (event) {
              const source = overview.sources.find((item) => item.url === event.sourceUrl);
              this.eventForm = {
                slug: event.slug,
                name: event.name,
                occurredOn: event.occurredOn?.slice(0, 10) ?? '',
                venue: event.venue ?? '',
                description: event.description ?? '',
                captureStatus: event.captureStatus,
                verificationState: event.verificationState,
                sourceKey: source?.key ?? '',
                sourceUrl: event.sourceUrl ?? '',
                public: true,
              };
              this.eventFormHydrated = true;
            }
          }
          if (!this.milestoneForm.mouId && this.verifiedMous().length) {
            this.milestoneForm.mouId = this.verifiedMous()[0].id;
          }
          this.cdr.markForCheck();
        },
        error: (err) => {
          this.loadFailed.set(true);
          // The first load shows ui-async's error + Retry; a failed refresh keeps the desk and toasts.
          if (this.overview()) this.fail(err, 'Could not load the industries data desk.');
        },
      });
  }

  setPanel(key: string): void {
    if (PANELS.includes(key as DeskPanel)) this.activePanel.set(key as DeskPanel);
  }

  panelCount(panel: DeskPanel): number | null {
    if (panel === 'review') return this.candidates().length;
    if (panel === 'progress') return this.staleMous().length;
    if (panel === 'sources') return this.sources().length;
    return null;
  }

  onCsvFile(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    const reader = new FileReader();
    reader.onload = () => {
      this.csvText = typeof reader.result === 'string' ? reader.result : '';
      this.cdr.markForCheck();
      this.toast.info(this.i18n.tf('{name} is ready to stage. Review the rows, then import.', { name: file.name }));
    };
    reader.onerror = () => this.toast.error(this.i18n.t('The selected CSV could not be read.'));
    reader.readAsText(file);
    input.value = '';
  }

  importCsv(): void {
    if (!this.csvText.trim()) {
      this.toast.error(this.i18n.t('Paste or upload at least one CSV row.'));
      return;
    }
    this.running.set('csv');
    this.industries.importCandidateCsv(this.csvText)
      .pipe(finalize(() => this.running.set(null)))
      .subscribe({
        next: (result) => {
          this.toast.success(
            this.i18n.tf(result.written === 1
              ? '{n} agreement candidate staged for review. Nothing was published.'
              : '{n} agreement candidates staged for review. Nothing was published.', { n: result.written }),
          );
          this.activePanel.set('review');
          this.load();
        },
        error: (err) => this.fail(err, 'The CSV could not be staged.'),
      });
  }

  saveEvent(): void {
    this.running.set('event');
    this.industries.upsertEvent({ ...this.eventForm })
      .pipe(finalize(() => this.running.set(null)))
      .subscribe({
        next: () => {
          this.toast.success(this.i18n.tf('{name} was saved. Agreement candidates are still reviewed separately.', { name: this.eventForm.name }));
          this.load();
        },
        error: (err) => this.fail(err, 'The event shell could not be saved.'),
      });
  }

  saveSource(): void {
    this.running.set('source');
    this.industries.upsertSource({ ...this.sourceForm })
      .pipe(finalize(() => this.running.set(null)))
      .subscribe({
        next: () => {
          this.toast.success(this.i18n.tf('{name} was added to the provenance register.', { name: this.sourceForm.name }));
          this.load();
        },
        error: (err) => this.fail(err, 'The source could not be saved.'),
      });
  }

  async review(candidate: IndustryCandidate, action: 'accept' | 'reject'): Promise<void> {
    if (action === 'reject') {
      const ok = await this.confirm.ask({
        title: this.i18n.t('Reject this candidate?'),
        message: this.i18n.tf('“{title}” will not enter the verified register. It stays in the audit trail.', { title: this.candidateTitle(candidate) }),
        confirmLabel: this.i18n.t('Reject'),
        destructive: true,
      });
      if (!ok) return;
    }
    this.running.set(`review-${candidate.id}`);
    this.industries.reviewCandidate(candidate.id, action, this.reviewNotes[candidate.id] ?? '')
      .pipe(finalize(() => this.running.set(null)))
      .subscribe({
        next: () => {
          this.toast.success(this.i18n.t(action === 'accept'
            ? 'Candidate accepted into the verified agreement register.'
            : 'Candidate rejected and retained in the audit trail.'));
          this.load();
        },
        error: (err) => this.fail(err, 'The review decision could not be saved.'),
      });
  }

  saveMilestone(): void {
    if (!this.milestoneForm.mouId) {
      this.toast.error(this.i18n.t('Choose a verified agreement.'));
      return;
    }
    const mouId = this.milestoneForm.mouId;
    const { mouId: _ignored, ...payload } = this.milestoneForm;
    this.running.set('milestone');
    this.industries.addMilestone(mouId, payload)
      .pipe(finalize(() => this.running.set(null)))
      .subscribe({
        next: () => {
          this.toast.success(this.i18n.t('The sourced milestone was appended and the current project stage was updated.'));
          this.milestoneForm.note = '';
          this.milestoneForm.sourceUrl = '';
          this.cdr.markForCheck();
          this.load();
        },
        error: (err) => this.fail(err, 'The milestone could not be saved.'),
      });
  }

  saveConstraint(): void {
    const payload = {
      ...this.constraintForm,
      districtLgd: this.constraintForm.districtLgd ?? 0,
      mouId: this.constraintForm.mouId || undefined,
    };
    this.running.set('constraint');
    this.industries.addConstraint(payload)
      .pipe(finalize(() => this.running.set(null)))
      .subscribe({
        next: () => {
          this.toast.success(this.i18n.t('The issue was recorded. Public visibility follows the selected setting.'));
          this.constraintForm.title = '';
          this.constraintForm.detail = '';
          this.cdr.markForCheck();
          this.load();
        },
        error: (err) => this.fail(err, 'The issue could not be saved.'),
      });
  }

  sync(source: SyncKey): void {
    const request = source === 'udyam' ? this.industries.syncUDYAM() : this.industries.syncSIPCOT();
    const name = source.toUpperCase();
    this.running.set(`sync-${source}`);
    request.pipe(finalize(() => this.running.set(null))).subscribe({
      next: () => {
        this.toast.success(this.i18n.tf('{name} sync completed and the source snapshot was refreshed.', { name }));
        this.load();
      },
      error: (err) => this.fail(err, source === 'udyam' ? 'UDYAM sync failed.' : 'SIPCOT sync failed.'),
    });
  }

  candidateTitle(candidate: IndustryCandidate): string {
    return this.payloadString(candidate, 'title') || candidate.externalRef || this.i18n.tf('Candidate {id}', { id: candidate.id });
  }

  confidenceLabel(candidate: IndustryCandidate): string {
    return candidate.confidence !== undefined && candidate.confidence !== null
      ? this.i18n.tf('{pct}% confidence', { pct: Math.round(candidate.confidence * 100) })
      : this.i18n.t('Manual confidence');
  }

  candidateCompanies(candidate: IndustryCandidate): string {
    const value = candidate.payload['companyNames'];
    if (Array.isArray(value)) return value.filter((item): item is string => typeof item === 'string').join(', ');
    return this.payloadString(candidate, 'company');
  }

  candidateDistricts(candidate: IndustryCandidate): string {
    const value = candidate.payload['districtLgdCodes'];
    if (!Array.isArray(value) || value.length === 0) return this.i18n.t('District not linked');
    const names = value.map((code) => {
      const district = this.districts().find((item) => item.lgdCode === Number(code));
      return district?.name ?? `LGD ${code}`;
    });
    return names.join(', ');
  }

  candidateAmount(candidate: IndustryCandidate): number | null {
    const value = candidate.payload['committedInvestmentCrore'];
    return typeof value === 'number' ? value : null;
  }

  candidateJobs(candidate: IndustryCandidate): number | null {
    const value = candidate.payload['committedJobs'];
    return typeof value === 'number' ? value : null;
  }

  candidateSourceUrl(candidate: IndustryCandidate): string {
    const direct = this.payloadString(candidate, 'sourceUrl');
    if (direct) return direct;
    return this.sources().find((source) => source.key === candidate.sourceKey)?.url ?? '';
  }

  candidateEvidence(candidate: IndustryCandidate): string {
    return this.payloadString(candidate, 'evidenceNote') || this.i18n.t('No evidence note supplied.');
  }

  candidateSector(candidate: IndustryCandidate): string {
    return this.payloadString(candidate, 'sector') || this.i18n.t('Sector not classified');
  }

  candidateSignedOn(candidate: IndustryCandidate): string {
    return this.payloadString(candidate, 'signedOn');
  }

  candidateStage(candidate: IndustryCandidate): string {
    return this.stageLabel(this.payloadString(candidate, 'projectStage') || 'status_not_published');
  }

  mouLabel(mou: InvestmentMou): string {
    const company = mou.parties.find((party) => party.isPrimary)?.name;
    return company ? `${company} — ${mou.title}` : mou.title;
  }

  /** Translated stage label; unknown stages fall back to the raw value, de-snaked. */
  stageLabel(value: string): string {
    const label = STAGE_LABELS[value];
    return label ? this.i18n.t(label) : value.replaceAll('_', ' ');
  }

  sourceKindLabel(kind: string): string {
    const label = SOURCE_KIND_LABELS[kind];
    return label ? this.i18n.t(label) : kind;
  }

  sourceKindBadge(kind: string): BadgeVariants['variant'] {
    return kind === 'official' ? 'civic' : kind === 'operator' ? 'brand' : 'secondary';
  }

  isRunning(key: string): boolean {
    return this.running() === key;
  }

  private payloadString(candidate: IndustryCandidate, key: string): string {
    const value = candidate.payload[key];
    return typeof value === 'string' ? value : '';
  }

  /** Error toast: the translated fallback as the title, the server's message (if any) as detail. */
  private fail(error: unknown, fallback: string): void {
    const detail = this.serverMessage(error);
    this.toast.error(this.i18n.t(fallback), detail ? { description: detail } : {});
  }

  private serverMessage(error: unknown): string {
    const candidate = error as {
      error?: { error?: string | { message?: string }; message?: string };
      message?: string;
    };
    const nested = candidate?.error?.error;
    if (typeof nested === 'string' && nested) return nested;
    if (nested && typeof nested === 'object' && nested.message) return nested.message;
    return candidate?.error?.message || candidate?.message || '';
  }
}
