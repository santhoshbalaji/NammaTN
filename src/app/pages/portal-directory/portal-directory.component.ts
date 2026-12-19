import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import {
  LucideDynamicIcon, LucideSearch, LucideBuilding2, LucideArrowRight,
  LucideBuilding, LucideWallet, LucideHeart, LucideBookOpen, LucideSun, LucideZap,
  LucideSettings, LucideShield, LucideUsers, LucideCompass,
  provideLucideIcons
} from '@lucide/angular';
import { InputDirective } from '../../ui/input.directive';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { AsyncComponent } from '../../ui/async.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { DashboardPageComponent } from '../../ui/dashboard/dashboard-page.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { categoryStyle } from '../../core/departments/category-style';
import { DepartmentService } from '../../core/departments/department.service';
import { Department } from '../../core/departments/department.models';
import { I18nService } from '../../core/i18n/i18n.service';
import { resolvePortalForDepartment } from '../../core/portal/portal-modules';

/** One department card on the directory. */
interface PortalCard {
  dept: Department;
  route: string;
  queryParams?: Record<string, string>;
  specialized: boolean;
}

/**
 * `/portal` directory — the admin-only landing page for the one-door smart
 * link (see `portal-landing.guard.ts`). Every other staff role is redirected
 * straight to their standalone portal; only a plain admin, who can
 * legitimately act across every department, lands here and picks one.
 *
 * Each card resolves its destination via `resolvePortalForDepartment` (the
 * single source of truth in `core/portal/portal-modules.ts`) — specialized
 * departments (Health/Police/Finance) go to their own portal shell, every
 * other department opens the generic Department Portal scoped to its slug.
 * Cards reuse the sector emblem system (`categoryStyle`) shared with the
 * departments directory so the page carries the same visual identity.
 */
@Component({
  selector: 'app-portal-directory',
  imports: [
    InputDirective, EmptyStateComponent, HlmBadge, AsyncComponent, ListCardComponent, NoticeComponent, DashboardPageComponent,
    PageHeaderComponent, PanelComponent, LucideDynamicIcon, LucideSearch, LucideBuilding2, LucideArrowRight,
  ],
  providers: [provideLucideIcons(LucideBuilding, LucideWallet, LucideHeart, LucideBookOpen,
    LucideSun, LucideZap, LucideSettings, LucideShield, LucideUsers, LucideCompass, LucideBuilding2)],
  templateUrl: './portal-directory.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './portal-directory.component.css'
})
export class PortalDirectoryComponent implements OnInit {
  private readonly departmentService = inject(DepartmentService);
  readonly i18n = inject(I18nService);
  readonly catStyle = categoryStyle;

  readonly loading = signal(true);
  readonly error = signal('');
  readonly departments = signal<Department[]>([]);
  readonly query = signal('');

  /** All cards matching the search, alphabetical within each group. */
  private readonly filtered = computed<PortalCard[]>(() => {
    const q = this.query().trim().toLowerCase();
    return this.departments()
      .map((dept): PortalCard => {
        const resolved = resolvePortalForDepartment(dept.id);
        return { dept, route: resolved.route, queryParams: resolved.queryParams, specialized: resolved.specialized };
      })
      .filter((c) =>
        !q ||
        c.dept.name.toLowerCase().includes(q) ||
        (c.dept.shortName ?? '').toLowerCase().includes(q) ||
        (c.dept.category ?? '').toLowerCase().includes(q))
      .sort((a, b) => a.dept.name.localeCompare(b.dept.name));
  });

  /** Departments with a dedicated portal shell (Health / Police / Finance). */
  readonly specializedCards = computed(() => this.filtered().filter((c) => c.specialized));
  /** Everything else — opens the generic Department Portal scoped to the slug. */
  readonly genericCards = computed(() => this.filtered().filter((c) => !c.specialized));
  readonly total = computed(() => this.filtered().length);

  ngOnInit(): void {
    this.departmentService.departments().subscribe({
      next: (d) => { this.departments.set(d); this.loading.set(false); },
      error: () => {
        this.error.set(this.i18n.t('Could not load the department list. Please try again.'));
        this.loading.set(false);
      }
    });
  }

  setQuery(value: string): void {
    this.query.set(value);
  }

  /** "shortName · category" sub-line, skipping the shortName when it just
   *  repeats the category (e.g. Health's shortName is also "Health"). */
  subLine(dept: Department): string {
    const category = this.i18n.t(dept.category);
    const short = dept.shortName?.trim();
    if (!short || short.toLowerCase() === dept.category.toLowerCase() || short === category) return category;
    return `${short} · ${category}`;
  }
}
