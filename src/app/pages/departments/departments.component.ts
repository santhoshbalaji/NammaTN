import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideDynamicIcon, LucideUsers, LucideIdCard, LucideCrown,
  LucideBuilding, LucideWallet, LucideHeart, LucideBookOpen, LucideSun, LucideZap,
  LucideSettings, LucideShield, LucideCompass, provideLucideIcons
} from '@lucide/angular';
import { HlmAvatarImports } from '@spartan-ng/helm/avatar';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from '../../ui/directory-page.component';
import { injectDirectoryI18n } from '../../ui/directory/directory.i18n';
import { DisplayCasePipe } from '../../ui/display-text';
import { FilterTagComponent } from '../../ui/filter-tag.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PagerComponent } from '../../ui/pager.component';
import { StatTileComponent } from '../../ui/stat-tile.component';
import { categoryStyle } from '../../core/departments/category-style';
import { Department, OrgMember } from '../../core/departments/department.models';
import { DepartmentService } from '../../core/departments/department.service';
import { OfficerAssignment } from '../../core/ais-officers/officer-assignment.models';
import { AISOfficerService } from '../../core/ais-officers/ais-officer.service';
import { GovernmentOfficial } from '../../core/government/government.models';
import { GovernmentService } from '../../core/government/government.service';

/** A person as shown on a directory card (minister or officer). */
interface PersonView {
  name: string;
  sub: string;
  cadre: string;
  photoUrl?: string;
  constituency?: string;
}

/** One department's row in the unified directory. */
interface DeptCard {
  dept: Department;
  minister: PersonView | null;
  lead: PersonView | null;
  officerCount: number;
  /** Named posts on the org tree (minister + officers + staff). */
  personnel: number;
}

/**
 * Government directory (Departments tab, on the directory pattern) — the single page that represents what the old Departments,
 * Ministers and Officers pages each did, woven together. Every department is a card
 * carrying its minister (from the org tree's Minister node) and its officers summary
 * (Secretary + count, with IAS/IPS/IFS badges). Search spans departments, ministers
 * and officers; category chips filter. Each card opens the full department page,
 * where the complete org tree, promises and issues live (and admins map officers).
 */
@Component({
  selector: 'app-departments',
  imports: [RouterLink, LucideDynamicIcon, HlmAvatarImports, HlmBadge, HlmButton, DisplayCasePipe,
    AsyncComponent, DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, FilterChipsComponent,
    FilterTagComponent, ListCardComponent, PageHeaderComponent, PagerComponent, StatTileComponent,
    LucideIdCard, LucideCrown],
  providers: [provideLucideIcons(LucideBuilding, LucideWallet, LucideHeart, LucideBookOpen,
    LucideSun, LucideZap, LucideSettings, LucideShield, LucideUsers, LucideCompass)],
  templateUrl: './departments.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './departments.component.css'
})
export class DepartmentsComponent implements OnInit {
  private readonly service = inject(DepartmentService);
  private readonly ais = inject(AISOfficerService);
  private readonly govt = inject(GovernmentService);
  readonly i18n = injectDirectoryI18n();

  readonly catStyle = categoryStyle;
  /** Chip value for "every category" (the URL omits it). */
  readonly ALL = 'All';

  /** Search, category and page live in the query string (?q=…&category=…&page=2)
   *  so a filtered directory can be linked and Back restores it. */
  readonly list = urlListState({ q: '', category: '' }, { pageSize: 24, pageSizes: [24, 48, 96] });
  readonly query = computed(() => this.list.get('q'));
  readonly category = computed(() => this.list.get('category'));

  loading = signal(true);
  error = signal('');
  departments = signal<Department[]>([]);
  assignments = signal<OfficerAssignment[]>([]);
  private officials = signal<GovernmentOfficial[]>([]);

  private officialPhotoMap = computed<Record<string, string>>(() => {
    const map: Record<string, string> = {};
    for (const o of this.officials()) {
      if (o.photoUrl) map[o.name] = o.photoUrl;
    }
    return map;
  });

  private officialConstituencyMap = computed<Record<string, string>>(() => {
    const map: Record<string, string> = {};
    for (const o of this.officials()) {
      if (o.constituency) map[o.name] = o.constituency;
    }
    return map;
  });

  // ── KPIs ──
  totalDepartments = computed(() => this.departments().length);
  mappedDepartments = computed(() => this.departments().filter((d) => d.org?.length).length);
  personnel = computed(() => this.departments().reduce((s, d) => s + DepartmentService.countMembers(d.org), 0));
  officersIdentified = computed(() => this.departments().reduce((s, d) => s + DepartmentService.countOfficers(d.org), 0));

  /** org_member id → mapped officer assignment, for quick lookup. */
  private assignmentMap = computed(() => {
    const m = new Map<number, OfficerAssignment>();
    for (const a of this.assignments()) {
      if (a.targetType === 'org_member') m.set(a.targetId, a);
    }
    return m;
  });

  categories = computed(() => {
    const set = new Set<string>();
    for (const d of this.departments()) {
      if (d.category) set.add(d.category);
    }
    return [this.ALL, ...Array.from(set).sort()];
  });

  /** Category chips with per-category department counts. */
  readonly chipOptions = computed<FilterChipOption[]>(() => {
    const all = this.departments();
    return this.categories().map((c) => ({
      value: c,
      label: this.i18n.t(c),
      count: c === this.ALL ? all.length : all.filter((d) => d.category === c).length,
    }));
  });

  readonly state = computed<AsyncState>(() =>
    this.error() ? 'error' : this.loading() ? 'loading' : this.cards().length === 0 ? 'empty' : 'ready');

  /** Per-department directory cards, filtered by category + a search that spans
   *  department name, minister and every officer, then ordered by category. */
  readonly cards = computed<DeptCard[]>(() => {
    const map = this.assignmentMap();
    const q = this.query().trim().toLowerCase();
    const cat = this.category();
    return this.departments()
      .map((d) => this.toCard(d, map))
      .filter((c) => {
        if (cat && cat !== this.ALL && c.dept.category !== cat) return false;
        if (!q) return true;
        const hay = [
          c.dept.name, c.dept.nameLocal, c.dept.shortName, c.dept.category, c.dept.description, c.minister?.name,
          ...this.officersOf(c.dept, map).map((o) => o.name)
        ].filter(Boolean).join(' ').toLowerCase();
        return hay.includes(q);
      })
      .sort((a, b) => a.dept.category.localeCompare(b.dept.category) || a.dept.name.localeCompare(b.dept.name));
  });

  /** The current page of the filtered cards. */
  readonly view = computed(() => pageSlice(this.cards(), this.list.page(), this.list.pageSize()));

  go(page: number): void {
    this.list.go(page);
    if (typeof document !== 'undefined') document.getElementById('departments-list-head')?.scrollIntoView?.({ block: 'start' });
  }

  ngOnInit(): void {
    this.load();
    this.ais.assignments().subscribe({ next: (a) => this.assignments.set(a), error: () => {} });
    this.govt.officials().subscribe({ next: (o) => this.officials.set(o), error: () => {} });
  }

  load(): void {
    this.loading.set(true);
    this.error.set('');
    this.service.departments().subscribe({
      next: (d) => { this.departments.set(d); this.loading.set(false); },
      error: () => { this.error.set(this.i18n.t('Could not load the government directory. Please try again.')); this.loading.set(false); }
    });
  }

  setQuery(value: string): void {
    // Keystrokes replace the history entry instead of pushing one each.
    this.list.setFilters({ q: value }, { replace: true });
  }

  /** Clicking the active category (or "All") falls back to every category. */
  selectCategory(c: string): void {
    const next = c === this.ALL || c === this.category() ? '' : c;
    this.list.setFilters({ category: next });
  }

  private toCard(d: Department, map: Map<number, OfficerAssignment>): DeptCard {
    const officers = this.officersOf(d, map);
    return { dept: d, minister: this.ministerOf(d), lead: officers[0] ?? null, officerCount: officers.length, personnel: DepartmentService.countMembers(d.org) };
  }

  private flatten(members?: OrgMember[]): OrgMember[] {
    const out: OrgMember[] = [];
    const walk = (m: OrgMember) => { out.push(m); (m.reports ?? []).forEach(walk); };
    (members ?? []).forEach(walk);
    return out;
  }

  /** The portfolio minister — the named Minister node at the top of the org tree. */
  private ministerOf(d: Department): PersonView | null {
    const m = this.flatten(d.org).find((n) => n.level === 'Minister' && n.name);
    if (!m) return null;
    const name = this.nameWithoutCadre(m.name);
    return { name, sub: m.designation, cadre: '', photoUrl: this.officialPhotoMap()[name], constituency: this.officialConstituencyMap()[name] };
  }

  /** Every named officer post (Secretary, HODs, field) — a mapped AIS officer wins. */
  private officersOf(d: Department, map: Map<number, OfficerAssignment>): PersonView[] {
    return this.flatten(d.org)
      .filter((n) => n.level !== 'Minister')
      .map((n) => {
        const asg = map.get(n.id);
        const name = asg ? asg.officerName : (n.name ? this.nameWithoutCadre(n.name) : '');
        const cadre = asg ? asg.officerService : this.cadre(n.name);
        return { name, sub: n.designation, cadre };
      })
      .filter((o) => o.name);
  }

  initials(text?: string): string {
    const cleaned = (text ?? '').replace(/\b(IAS|IPS|IFS|Dr\.?|Thiru\.?|Tmt\.?|Selvi\.?|Hon'ble)\b/gi, '').trim();
    // Titles and post-nominals (", I.A.S.", ", Ph.D.") follow the first comma.
    const parts = cleaned.split(",")[0].split(/[^\p{L}]+/u).filter(Boolean);
    if (!parts.length) return '?';
    return (parts.length > 1 ? parts[0][0] + parts[parts.length - 1][0] : parts[0].slice(0, 2)).toUpperCase();
  }

  ministerSlug(name: string): string {
    return name.trim().toLowerCase().replace(/[^\p{L}\p{N}]+/gu, '-').replace(/^-|-$/g, '');
  }

  private cadre(name?: string): string {
    const m = (name ?? '').match(/\b(IAS|IPS|IFS)\b/i);
    return m ? m[1].toUpperCase() : '';
  }

  private nameWithoutCadre(name?: string): string {
    return (name ?? '').replace(/[,\s]+\b(IAS|IPS|IFS)\b\.?/i, '').trim();
  }
}
