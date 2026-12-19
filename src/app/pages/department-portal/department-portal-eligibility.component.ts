import { ChangeDetectionStrategy, ChangeDetectorRef, Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { OfficialService } from '../../core/official/official.service';
import { CadrePostService } from '../../core/cadre-posts/cadre-post.service';
import { CadrePost } from '../../core/departments/department.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { AsyncComponent } from '../../ui/async.component';
import { DataTableCellDirective, DataTableComponent, type DataTableColumn } from '../../ui/data-table.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { InputDirective } from '../../ui/input.directive';
import { PanelComponent } from '../../ui/panel.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';

/**
 * HR Management "Eligibility" portal tab (H2 extension, docs/nrd-hrm-
 * departmental-portals.md §5, §6.2) — the cadre_posts service-rules registry
 * (X3), browsable/filterable in one place for HR Management officials.
 *
 * READ-ONLY by design for this landing (deviation from the doc's optional
 * "add/edit affordance" — recorded in the H2/H3 build notes): cadre_posts is
 * curated, cited reference data (recruitment method, feeder post, qualifying
 * service, source + as-of), not a live operational registry like mineral
 * assets or water storage levels. A clean write surface needs its own
 * validation/versioning story (what happens to a post's history when a
 * Special Rule amendment changes its eligibility?) that's out of scope here;
 * shipping a write endpoint without that would just create a second,
 * un-curated source of truth next to the curated one. Reuses the same public
 * GET /cadre-posts the department-detail eligibility cards already call
 * (CadrePostService) — no duplicated fetch logic, no new backend surface.
 */
@Component({
  selector: 'app-department-portal-eligibility',
  imports: [
    RouterLink, EmptyStateComponent, HlmBadge, AsyncComponent, DataTableComponent, DataTableCellDirective, InputDirective,
    DashboardPageComponent, PageHeaderComponent, PanelComponent,
  ],
  template: `
    <ui-dashboard-page>
      <ui-page-header class="db-head" [level]="2" [title]="i18n.t('Eligibility')"
        [description]="scoped() ? i18n.t('Curated from Special Rules & TNPSC notifications — may lag amendments. Read-only here; source citations are on each row.') : ''" />

      @if (!scoped() && !loading()) {
        <ui-empty-state
          title="Not an HR Management assignment"
          message="The eligibility registry is for HR Management officials. Nothing to show here for your account.">
        </ui-empty-state>
      } @else {
        <ui-panel [title]="i18n.t('Key-post eligibility registry')" [count]="filtered().length">
            <input actions hlmInput class="el-search" type="search"
              [attr.placeholder]="i18n.t('Filter by designation or department…')"
              [attr.aria-label]="i18n.t('Filter cadre posts by designation or department')"
              (input)="query.set($any($event.target).value)" />
          <ui-async [state]="loadingPosts() ? 'loading' : 'ready'" [skeletonRows]="6">
            <ui-data-table [columns]="columns()" [rows]="filtered()" [rowKey]="postKey" [pageSize]="25" [pageSizes]="[25, 50, 100]"
              [caption]="i18n.t('Key-post eligibility registry')" [emptyText]="i18n.t('No cadre posts match your filter.')">
              <ng-template uiCell="designation" let-post><strong class="el-strong">{{ post.designation }}</strong></ng-template>
              <ng-template uiCell="cadre" let-post>
                <span hlmBadge variant="outline">{{ cadreTypeLabel(post.cadreType) }}</span>@if (post.service) { <span class="el-svc">{{ post.service }}</span> }
              </ng-template>
              <ng-template uiCell="department" let-post>
                @if (post.departmentSlug) {
                  <a class="el-link" [routerLink]="['/departments', post.departmentSlug]">{{ post.departmentSlug }}</a>
                } @else {
                  <span class="el-muted">{{ i18n.t('Cross-department') }}</span>
                }
              </ng-template>
              <ng-template uiCell="source" let-post><span class="el-source">{{ post.source }}</span></ng-template>
            </ui-data-table>
          </ui-async>
        </ui-panel>
      }
    </ui-dashboard-page>
  `,
  styles: [
    `
      .el-search { width: min(18rem, 100%); }
      .el-strong { color: var(--text-primary); font-weight: 600; }
      .el-svc { margin-left: var(--ds-space-2xs); color: var(--text-secondary); }
      .el-muted { color: var(--text-muted); font-style: italic; }
      .el-link { color: var(--text-brand); font-weight: 600; text-decoration: none; }
      .el-link:hover { text-decoration: underline; }
      .el-source { color: var(--text-muted); font-size: var(--ds-text-meta); }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DepartmentPortalEligibilityComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly official = inject(OfficialService);
  private readonly cadrePosts = inject(CadrePostService);
  private readonly cdr = inject(ChangeDetectorRef);

  readonly loading = signal(true);
  /** Whether the signed-in official holds an hr-management assignment — the
   *  nav already hides this tab otherwise, but a direct link degrades to an
   *  explanatory empty state rather than a blank page. */
  readonly scoped = signal(false);

  readonly loadingPosts = signal(true);
  readonly posts = signal<CadrePost[]>([]);
  readonly query = signal('');
  readonly postKey = (p: CadrePost) => p.id;
  readonly columns = computed<DataTableColumn<CadrePost>[]>(() => [
    { key: 'designation', header: this.i18n.t('Designation'), sortable: true },
    { key: 'cadre', header: this.i18n.t('Cadre'), sortable: true, value: (p) => p.cadreType },
    { key: 'department', header: this.i18n.t('Department'), sortable: true, value: (p) => p.departmentSlug ?? '' },
    { key: 'recruitment', header: this.i18n.t('Recruitment'), value: (p) => (p.recruitmentMethod ? this.recruitmentLabel(p.recruitmentMethod) : '—') },
    { key: 'feeder', header: this.i18n.t('Feeder post'), value: (p) => p.feederCategory || '—' },
    { key: 'qualifying', header: this.i18n.t('Qualifying service'), value: (p) => p.qualifyingService || '—' },
    { key: 'source', header: this.i18n.t('Source') },
  ]);

  readonly filtered = computed(() => {
    const needle = this.query().trim().toLowerCase();
    if (!needle) return this.posts();
    return this.posts().filter(
      (p) =>
        p.designation.toLowerCase().includes(needle) ||
        (p.departmentSlug ?? '').toLowerCase().includes(needle) ||
        (p.service ?? '').toLowerCase().includes(needle)
    );
  });

  ngOnInit(): void {
    this.official.myAssignments().subscribe({
      next: (r) => {
        const assignments = r.assignments ?? [];
        this.scoped.set(assignments.some((a) => a.departmentSlug === 'hr-management'));
        this.loading.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.loading.set(false);
        this.cdr.markForCheck();
      },
    });

    this.cadrePosts.list().subscribe({
      next: (posts) => {
        this.posts.set(posts);
        this.loadingPosts.set(false);
        this.cdr.markForCheck();
      },
      error: () => {
        this.loadingPosts.set(false);
        this.cdr.markForCheck();
      },
    });
  }

  cadreTypeLabel(cadreType: string): string {
    switch (cadreType) {
      case 'ais': return this.i18n.t('All-India Service');
      case 'state': return this.i18n.t('State cadre');
      case 'subordinate': return this.i18n.t('Subordinate cadre');
      default: return cadreType;
    }
  }

  recruitmentLabel(method: CadrePost['recruitmentMethod']): string {
    switch (method) {
      case 'direct': return this.i18n.t('Direct recruitment');
      case 'promotion': return this.i18n.t('By promotion');
      case 'both': return this.i18n.t('Direct recruitment & promotion');
      default: return method ?? '';
    }
  }
}
