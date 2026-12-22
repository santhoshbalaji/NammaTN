import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import { map } from 'rxjs';
import { LucidePhone, LucideMapPin, LucideGlobe, LucidePencil, LucideClock, LucideMegaphone } from '@lucide/angular';
import { HlmBadge, type BadgeVariants } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HospitalDetail, HospitalType } from '../../core/hospitals/hospital.models';
import { HospitalService } from '../../core/hospitals/hospital.service';
import { IssueService } from '../../core/issues/issue.service';
import { Issue } from '../../core/issues/issue.models';
import { AuthService } from '../../core/auth/auth.service';
import { MetaService } from '../../core/meta/meta.service';
import { hospitalMeta } from '../../core/meta/page-meta';
import { IssueStatusBadgeComponent } from '../../shared/issues/issue-status-badge.component';
import { TimeAgoPipe } from '../../shared/format/time-ago.pipe';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { TabNavComponent, type UiTab } from '../../ui/dashboard/tab-nav.component';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailMapComponent } from '../../ui/detail/detail-map.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { DisplayCasePipe, distinctParts } from '../../ui/display-text';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { StatTileComponent } from '../../ui/stat-tile.component';

/** Type badge tones — same mapping as the /hospitals list cards. */
const TYPE_BADGE: Partial<Record<HospitalType, BadgeVariants['variant']>> = {
  'Medical College': 'brand',
  PHC: 'resolved',
  ESI: 'pending',
  AYUSH: 'civic',
};

/**
 * /hospitals/:id — one hospital on `ui-detail-page`: breadcrumb, header
 * (name, Tamil name, place meta line, type badges, manage link, the red
 * "Report an issue here"), link tabs (Overview · Facilities · Staff,
 * `?tab=`), the KPI strip, main panels (specialties, reported issues) and the
 * right rail (location mini map + address, contact).
 */
@Component({
  selector: 'app-hospital-detail',
  imports: [
    RouterLink,
    HlmBadge,
    HlmButton,
    AsyncComponent,
    BreadcrumbComponent,
    DetailMapComponent,
    DetailPageComponent,
    DisplayCasePipe,
    ListCardComponent,
    NoticeComponent,
    PageHeaderComponent,
    PanelComponent,
    StatTileComponent,
    TabNavComponent,
    LucidePhone,
    LucideMapPin,
    LucideGlobe,
    LucidePencil,
    LucideClock,
    LucideMegaphone,
    IssueStatusBadgeComponent,
    TimeAgoPipe,
  ],
  templateUrl: './hospital-detail.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './hospital-detail.component.css',
})
export class HospitalDetailComponent implements OnInit {
  private readonly service = inject(HospitalService);
  private readonly issues = inject(IssueService);
  private readonly route = inject(ActivatedRoute);
  readonly auth = inject(AuthService);
  readonly i18n = injectDetailI18n();
  private readonly meta = inject(MetaService);

  readonly loading = signal(true);
  readonly error = signal('');
  readonly detail = signal<HospitalDetail | null>(null);

  /** Issues citizens have reported about this hospital. */
  readonly reportedIssues = signal<Issue[]>([]);
  readonly issuesLoading = signal(true);

  /** IDs of hospitals this user stewards (populated only when role = hospital_manager). */
  private readonly managedIds = signal<Set<number>>(new Set());

  readonly state = computed<AsyncState>(() => (this.loading() ? 'loading' : this.error() ? 'error' : 'ready'));
  readonly issuesState = computed<AsyncState>(() =>
    this.issuesLoading() ? 'loading' : this.reportedIssues().length ? 'ready' : 'empty');

  readonly canManage = computed(() => {
    if (!this.auth.isAuthenticated()) return false;
    if (this.auth.hasRole('admin')) return true;
    if (this.auth.hasRole('hospital_manager')) {
      const d = this.detail();
      return d != null && this.managedIds().has(d.id);
    }
    return false;
  });

  /** Current tab from `?tab=` (Overview when absent / unknown) — real links, Back/Forward-safe. */
  readonly tab = toSignal(
    this.route.queryParamMap.pipe(map((q) => {
      const t = q.get('tab');
      return t === 'facilities' || t === 'staff' ? t : 'overview';
    })),
    { initialValue: 'overview' as const },
  );
  /** Facilities and Staff appear once the hospital has recorded some (or when linked to directly). */
  readonly tabItems = computed<UiTab[]>(() => {
    const d = this.detail();
    const items: UiTab[] = [{ key: 'overview', label: this.i18n.t('Overview'), queryParams: { tab: null } }];
    if (d?.facilities.length || this.tab() === 'facilities') items.push({ key: 'facilities', label: this.i18n.t('Facilities'), queryParams: { tab: 'facilities' } });
    if (d?.staff.length || this.tab() === 'staff') items.push({ key: 'staff', label: this.i18n.t('Staff'), queryParams: { tab: 'staff' } });
    return items;
  });

  /**
   * The official facility list has no beds, timings or emergency data, so an
   * unset value means "unknown": only recorded values are shown, never "No".
   */
  readonly hasKpis = computed(() => {
    const d = this.detail();
    return !!d && (d.bedsTotal > 0 || d.bedsAvailable != null || d.is24h || d.isEmergency || d.accreditation.length > 0);
  });

  private id = 0;

  ngOnInit(): void {
    this.id = Number(this.route.snapshot.paramMap.get('id'));
    if (!this.id) {
      this.error.set('Invalid hospital ID.');
      this.loading.set(false);
      this.issuesLoading.set(false);
      this.meta.noindex();
      return;
    }
    this.load();

    // Issues citizens have reported about this hospital (linked via hospitalId).
    this.issues.list({ hospitalId: this.id, sort: 'recent', limit: 10 }).subscribe({
      next: (list) => { this.reportedIssues.set(list); this.issuesLoading.set(false); },
      error: () => this.issuesLoading.set(false),
    });

    // Pre-load the managed-ids set for hospital_manager role users.
    if (this.auth.hasRole('hospital_manager')) {
      this.service.myHospitals().subscribe({
        next: (res) => this.managedIds.set(new Set((res.hospitals ?? []).map((h) => h.id))),
        error: () => { /* non-critical — canManage stays false */ },
      });
    }
  }

  load(): void {
    if (!this.id) return;
    this.loading.set(true);
    this.error.set('');
    this.service.get(this.id).subscribe({
      next: (d) => {
        this.detail.set(d);
        this.loading.set(false);
        this.meta.set(hospitalMeta(d, this.i18n));
      },
      error: (e: { status?: number }) => {
        this.error.set('Could not load hospital details.');
        this.loading.set(false);
        // A definite 404 de-indexes the URL; transient errors never do.
        if (e?.status === 404) this.meta.noindex();
      },
    });
  }

  /** "District · Taluk" with case-insensitive repeats dropped. */
  placeLine(...parts: (string | null | undefined)[]): string {
    return distinctParts(parts).join(' · ');
  }

  typeBadge(type: string): BadgeVariants['variant'] {
    return TYPE_BADGE[type as HospitalType] ?? 'secondary';
  }
}
